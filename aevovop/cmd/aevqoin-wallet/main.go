// Command aevqoin-wallet is the AevQoin wallet CLI: key generation and seed
// backup, balance and history reads from a node, and wallet-signed transfer
// broadcast. The keystore and the signing digest are shared with the node
// through internal/walletstore and internal/rewards, so the CLI cannot drift
// from the address derivation or the signature scheme it broadcasts to.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/walletstore"
)

const (
	defaultNodeURL   = "http://127.0.0.1:8090"
	defaultKeystore  = "~/.aevqoin/wallet.json"
	apiPrefix        = "/api/aevovop"
	httpTimeout      = 30 * time.Second
	walletsEndpoint  = apiPrefix + "/wallets"
	transferEndpoint = walletsEndpoint + "/transfer-signed"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "keygen":
		err = runKeygen(os.Args[2:])
	case "backup":
		err = runBackup(os.Args[2:])
	case "restore":
		err = runRestore(os.Args[2:])
	case "address":
		err = runAddress(os.Args[2:])
	case "balance":
		err = runBalance(os.Args[2:])
	case "history":
		err = runHistory(os.Args[2:])
	case "send":
		err = runSend(os.Args[2:])
	case "help", "-h", "--help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "aevqoin-wallet: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `aevqoin-wallet — AevQoin wallet CLI

Commands:
  keygen                     generate a BIP-340 wallet key into the keystore
  backup --dest PATH         copy the keystore to a backup file
  restore --src PATH         install a backup file as the keystore
  address                    print the keystore's address
  balance                    print the wallet's balance from the node
  history                    print recent transactions for the wallet address
  send --to ADDR --amount N  sign a transfer with the wallet key and broadcast it

Global flags:
  --keystore PATH   keystore file (default %s)
  --node URL        node API base URL (default %s)
  --force           overwrite an existing keystore file
`, defaultKeystore, defaultNodeURL)
}

func expandHome(p string) string {
	if len(p) > 1 && p[0] == '~' && (p[1] == '/' || p[1] == os.PathSeparator) {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// runKeygen generates a fresh wallet. An existing keystore is kept unless
// --force is given: a keygen that silently replaced a seed would destroy
// the only copy of funds.
func runKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	ksPathFlag, _ := registerWalletFlags(fs)
	force := fs.Bool("force", false, "overwrite an existing keystore")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ksPath := expandHome(*ksPathFlag)

	if !*force {
		if _, err := os.Stat(ksPath); err == nil {
			return fmt.Errorf("keystore %s already exists; pass --force to replace it", ksPath)
		}
	}

	ks, err := walletstore.Generate()
	if err != nil {
		return err
	}
	if err := walletstore.Save(ks, ksPath); err != nil {
		return err
	}

	fmt.Printf("address:    %s\n", ks.Address)
	fmt.Printf("public key: %s\n", ks.PublicKey)
	fmt.Printf("keystore:   %s (mode 0600)\n", ksPath)
	fmt.Println("Back up the keystore file now; it is the only copy of the seed.")
	return nil
}

func runBackup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	ksPathFlag, _ := registerWalletFlags(fs)
	dest := fs.String("dest", "", "backup file to write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dest == "" {
		return fmt.Errorf("backup needs --dest PATH")
	}
	ksPath := expandHome(*ksPathFlag)
	destPath := expandHome(*dest)

	ks, err := walletstore.Load(ksPath)
	if err != nil {
		return err
	}
	if err := walletstore.Save(ks, destPath); err != nil {
		return err
	}

	fmt.Printf("backup written to %s\n", destPath)
	return nil
}

func runRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	ksPathFlag, _ := registerWalletFlags(fs)
	src := fs.String("src", "", "backup file to restore")
	force := fs.Bool("force", false, "overwrite an existing keystore")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *src == "" {
		return fmt.Errorf("restore needs --src PATH")
	}
	ksPath := expandHome(*ksPathFlag)

	ks, err := walletstore.Load(expandHome(*src))
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if !*force {
		if _, err := os.Stat(ksPath); err == nil {
			return fmt.Errorf("keystore %s already exists; pass --force to replace it", ksPath)
		}
	}
	if err := walletstore.Save(ks, ksPath); err != nil {
		return err
	}

	fmt.Printf("restored %s\n", ks.Address)
	return nil
}

// registerWalletFlags adds the keystore and node flags shared by every
// command that reads the keystore or talks to a node.
func registerWalletFlags(fs *flag.FlagSet) (*string, *string) {
	return fs.String("keystore", defaultKeystore, "keystore file"),
		fs.String("node", defaultNodeURL, "node API base URL")
}

// loadKeystore registers the shared wallet flags on fs, parses args once,
// and loads the keystore. Commands with flags of their own register them on
// fs before calling this so a single Parse sees the whole command line.
func loadKeystore(fs *flag.FlagSet, args []string) (*walletstore.KeyStore, string, error) {
	ksPathFlag, nodeURLFlag := registerWalletFlags(fs)
	if err := fs.Parse(args); err != nil {
		return nil, "", err
	}

	ksPath := expandHome(*ksPathFlag)
	ks, err := walletstore.Load(ksPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", fmt.Errorf("no keystore at %s; run: aevqoin-wallet keygen", ksPath)
		}
		return nil, "", err
	}
	return ks, *nodeURLFlag, nil
}

func runAddress(args []string) error {
	fs := flag.NewFlagSet("address", flag.ContinueOnError)
	ks, _, err := loadKeystore(fs, args)
	if err != nil {
		return err
	}
	fmt.Println(ks.Address)
	return nil
}

func runBalance(args []string) error {
	fs := flag.NewFlagSet("balance", flag.ContinueOnError)
	ks, nodeURL, err := loadKeystore(fs, args)
	if err != nil {
		return err
	}

	var bal rewards.BalanceResponse
	if err := getJSON(nodeURL+walletsEndpoint+"/"+ks.Address+"/balance", &bal); err != nil {
		return err
	}

	fmt.Printf("address:  %s\n", bal.Address)
	fmt.Printf("balance:  %d base units (%s AEV)\n", bal.Balance, rewards.ToAEVString(bal.Balance))
	fmt.Printf("locked:   %d base units\n", bal.LockedBalance)
	fmt.Printf("staked:   %d base units\n", bal.StakedBalance)
	fmt.Printf("available: %d base units\n", bal.AvailableBalance)
	return nil
}

func runHistory(args []string) error {
	fs := flag.NewFlagSet("history", flag.ContinueOnError)
	limitFlag := fs.Int("limit", 20, "maximum transactions to print")
	ks, nodeURL, err := loadKeystore(fs, args)
	if err != nil {
		return err
	}

	var resp struct {
		Transactions []rewards.Transaction `json:"transactions"`
		Limit        int                   `json:"limit"`
		Offset       int                   `json:"offset"`
	}
	url := fmt.Sprintf("%s%s/%s/transactions?limit=%d", nodeURL, walletsEndpoint, ks.Address, *limitFlag)
	if err := getJSON(url, &resp); err != nil {
		return err
	}

	if len(resp.Transactions) == 0 {
		fmt.Println("no transactions for this address")
		return nil
	}
	for _, tx := range resp.Transactions {
		fmt.Printf("%s  %s  %s -> %s  %s AEV  fee %d  %s\n",
			tx.CreatedAt.Format(time.RFC3339),
			tx.ID,
			tx.From, tx.To,
			rewards.ToAEVString(tx.Amount),
			tx.Fee,
			tx.Status)
	}
	return nil
}

func runSend(args []string) error {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	to := fs.String("to", "", "recipient address")
	amount := fs.String("amount", "", "amount in AEV (decimal string)")
	nonce := fs.Uint64("nonce", 0, "transfer nonce (default: current time in nanoseconds)")
	ks, nodeURL, err := loadKeystore(fs, args)
	if err != nil {
		return err
	}
	if *to == "" || *amount == "" {
		return fmt.Errorf("send needs --to ADDRESS and --amount AMOUNT")
	}

	key, err := ks.KeyPair()
	if err != nil {
		return err
	}

	amountBase, err := rewards.ParseAmount(*amount)
	if err != nil {
		return fmt.Errorf("amount: %w", err)
	}

	req, err := rewards.BuildSignedWalletTransfer(key, *to, amountBase, *nonce)
	if err != nil {
		return err
	}

	var tx rewards.Transaction
	if err := postJSON(nodeURL+transferEndpoint, req, &tx); err != nil {
		return err
	}

	fmt.Printf("tx id:     %s\n", tx.ID)
	fmt.Printf("status:    %s\n", tx.Status)
	fmt.Printf("hash:      %s\n", tx.Hash)
	fmt.Printf("amount:    %s AEV (%d base units)\n", rewards.ToAEVString(tx.Amount), tx.Amount)
	fmt.Printf("fee:       %d base units\n", tx.Fee)
	return nil
}

func getJSON(url string, out interface{}) error {
	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return decodeError(resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func postJSON(url string, body, out interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("POST %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return decodeError(resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func decodeError(resp *http.Response) error {
	var body bytes.Buffer
	body.ReadFrom(resp.Body)
	msg := body.String()
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	return fmt.Errorf("node returned %s: %s", resp.Status, msg)
}
