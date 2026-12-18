package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/server"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/migrate"

	// Registers the node's collections and schema migrations.
	_ "github.com/aevov/aevovop/migrations"
)

// newTestNode boots a real PocketBase app in a temp data directory, applies
// every registered migration, and serves the node's actual route table. The
// CLI commands under test talk to this server over HTTP, the same way they
// talk to a deployed node.
func newTestNode(t *testing.T) (*pocketbase.PocketBase, *httptest.Server) {
	t.Helper()

	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	runner, err := migrate.NewRunner(app.DB(), pbmigrations.AppMigrations)
	if err != nil {
		t.Fatalf("migration runner: %v", err)
	}
	if _, err := runner.Up(); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	e, err := apis.InitApi(app)
	if err != nil {
		t.Fatalf("init api: %v", err)
	}
	if err := server.RegisterCustomRoutes(app, &core.ServeEvent{App: app, Router: e}); err != nil {
		t.Fatalf("register routes: %v", err)
	}
	ts := httptest.NewServer(e)
	t.Cleanup(ts.Close)
	return app, ts
}

func createWallet(t *testing.T, nodeURL, publicKey string) rewards.Wallet {
	t.Helper()

	var wallet rewards.Wallet
	body := map[string]string{"node_id": "wallet-cli-test", "public_key": publicKey}
	if err := postJSON(nodeURL+"/api/aevovop/wallets/create", body, &wallet); err != nil {
		t.Fatalf("POST wallets/create: %v", err)
	}
	return wallet
}

func getBalance(t *testing.T, nodeURL, address string) rewards.BalanceResponse {
	t.Helper()
	var bal rewards.BalanceResponse
	if err := getJSON(nodeURL+"/api/aevovop/wallets/"+address+"/balance", &bal); err != nil {
		t.Fatalf("GET balance: %v", err)
	}
	return bal
}

// TestWalletCLIKeygenSignBroadcastBalance is the unit-6 acceptance run:
// keygen → sign → broadcast → visible in balance, through the CLI commands
// themselves against a real node. It also grades the refusals: a replayed
// nonce, a tampered amount, a foreign key and an unsigned request are all
// rejected, and the rejection does not move the balance.
func TestWalletCLIKeygenSignBroadcastBalance(t *testing.T) {
	app, ts := newTestNode(t)
	nodeURL := ts.URL
	ctx := context.Background()

	// keygen: two wallets, one sender and one recipient.
	senderKSPath := filepath.Join(t.TempDir(), "sender.json")
	if err := runKeygen([]string{"--keystore", senderKSPath}); err != nil {
		t.Fatalf("keygen sender: %v", err)
	}
	senderKS, err := walletstore.Load(senderKSPath)
	if err != nil {
		t.Fatalf("load sender keystore: %v", err)
	}

	recipientKSPath := filepath.Join(t.TempDir(), "recipient.json")
	if err := runKeygen([]string{"--keystore", recipientKSPath}); err != nil {
		t.Fatalf("keygen recipient: %v", err)
	}
	recipientKS, err := walletstore.Load(recipientKSPath)
	if err != nil {
		t.Fatalf("load recipient keystore: %v", err)
	}

	// The CLI refuses to replace an existing keystore without --force.
	if err := runKeygen([]string{"--keystore", senderKSPath}); err == nil {
		t.Fatal("keygen overwrote an existing keystore without --force")
	}

	// Register both wallets on the node.
	senderWallet := createWallet(t, nodeURL, senderKS.PublicKey)
	if senderWallet.Address != senderKS.Address {
		t.Fatalf("node address %s does not match the CLI derivation %s", senderWallet.Address, senderKS.Address)
	}
	recipientWallet := createWallet(t, nodeURL, recipientKS.PublicKey)
	if recipientWallet.Address != recipientKS.Address {
		t.Fatalf("node address %s does not match the CLI derivation %s", recipientWallet.Address, recipientKS.Address)
	}

	// Fund the sender with 10 AEV.
	funded := int64(10 * rewards.BaseUnitsPerAEV)
	wm := rewards.NewWalletManager(app)
	if err := wm.UpdateBalance(ctx, senderKS.Address, funded, false); err != nil {
		t.Fatalf("fund sender: %v", err)
	}

	// balance before the send.
	before := getBalance(t, nodeURL, senderKS.Address)
	if before.Balance != funded {
		t.Fatalf("funded balance is %d, want %d", before.Balance, funded)
	}

	// send: 1.5 AEV from the CLI keystore. The fee is max(1%, 100000 base
	// units), so 15000 rounds up to the 1 AEV minimum.
	amountBase := int64(1500000)
	sendArgs := []string{
		"--keystore", senderKSPath,
		"--node", nodeURL,
		"--to", recipientKS.Address,
		"--amount", "1.5",
	}
	if err := runSend(sendArgs); err != nil {
		t.Fatalf("send: %v", err)
	}

	// visible in balance: sender paid amount + fee, recipient holds amount.
	senderAfter := getBalance(t, nodeURL, senderKS.Address)
	if want := funded - amountBase - 100000; senderAfter.Balance != want {
		t.Fatalf("sender balance is %d, want %d", senderAfter.Balance, want)
	}
	recipientAfter := getBalance(t, nodeURL, recipientKS.Address)
	if recipientAfter.Balance != amountBase {
		t.Fatalf("recipient balance is %d, want %d", recipientAfter.Balance, amountBase)
	}
	if got := rewards.ToAEVString(senderAfter.Balance); got != "8.400000" {
		t.Fatalf("sender AEV string is %q, want 8.400000", got)
	}
	if got := rewards.ToAEVString(recipientAfter.Balance); got != "1.500000" {
		t.Fatalf("recipient AEV string is %q, want 1.500000", got)
	}

	// history shows the confirmed transfer.
	var hist struct {
		Transactions []rewards.Transaction `json:"transactions"`
	}
	if err := getJSON(nodeURL+"/api/aevovop/wallets/"+senderKS.Address+"/transactions?limit=10", &hist); err != nil {
		t.Fatalf("GET history: %v", err)
	}
	if len(hist.Transactions) != 1 {
		t.Fatalf("history holds %d transactions, want 1", len(hist.Transactions))
	}
	tx := hist.Transactions[0]
	if tx.Status != rewards.TransactionStatusConfirmed || tx.Amount != amountBase || tx.Fee != 100000 {
		t.Fatalf("history row is %+v", tx)
	}
	if err := runHistory([]string{"--keystore", senderKSPath, "--node", nodeURL}); err != nil {
		t.Fatalf("history command: %v", err)
	}

	// Replay: the original signed request, rebuilt byte-for-byte from the
	// stored metadata so nonce and timestamp match what was accepted.
	original := walletTransferFromTx(t, tx)
	if status := postExpectingRefusal(t, nodeURL+"/api/aevovop/wallets/transfer-signed", original); status != http.StatusBadRequest {
		t.Fatalf("replayed transfer returned %d, want 400", status)
	}

	// Tamper: amount +1 with a fresh nonce, so the nonce check cannot
	// catch it and only signature verification can refuse the request.
	tampered := original
	tampered.Amount = original.Amount + 1
	tampered.Nonce = original.Nonce + 1
	if status := postExpectingRefusal(t, nodeURL+"/api/aevovop/wallets/transfer-signed", tampered); status != http.StatusBadRequest {
		t.Fatalf("tampered transfer returned %d, want 400", status)
	}

	// Foreign key: the recipient's key signing over the sender's fields,
	// with a fresh nonce so the refusal cannot come from the nonce check.
	foreign := *original
	foreign.Nonce = original.Nonce + 1
	foreign.PublicKey = recipientKS.PublicKey
	foreign.Signature = mustSign(t, mustKey(t, recipientKS),
		rewards.WalletTxDigest(original.From, original.To, original.Amount, original.Nonce, original.Timestamp))
	if status := postExpectingRefusal(t, nodeURL+"/api/aevovop/wallets/transfer-signed", foreign); status != http.StatusBadRequest {
		t.Fatalf("foreign-key transfer returned %d, want 400", status)
	}

	// Unsigned.
	unsigned := *original
	unsigned.Nonce = original.Nonce + 1
	unsigned.Signature = ""
	if status := postExpectingRefusal(t, nodeURL+"/api/aevovop/wallets/transfer-signed", unsigned); status != http.StatusBadRequest {
		t.Fatalf("unsigned transfer returned %d, want 400", status)
	}

	// None of the refusals moved the balances.
	finalSender := getBalance(t, nodeURL, senderKS.Address)
	if finalSender.Balance != senderAfter.Balance {
		t.Fatalf("sender balance moved after refusals: %d -> %d", senderAfter.Balance, finalSender.Balance)
	}
	finalRecipient := getBalance(t, nodeURL, recipientKS.Address)
	if finalRecipient.Balance != amountBase {
		t.Fatalf("recipient balance moved after refusals: %d -> %d", finalRecipient.Balance, amountBase)
	}

	// balance and address commands print from the node and the keystore.
	if err := runBalance([]string{"--keystore", senderKSPath, "--node", nodeURL}); err != nil {
		t.Fatalf("balance: %v", err)
	}
	if err := runAddress([]string{"--keystore", senderKSPath}); err != nil {
		t.Fatalf("address: %v", err)
	}
}

// TestWalletBackupRestoreRoundTrip grades the seed backup path: back up the
// keystore, replace it with a fresh keygen, restore the backup, and the
// original address and key are back.
func TestWalletBackupRestoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	ksPath := filepath.Join(dir, "wallet.json")
	backupPath := filepath.Join(dir, "wallet.backup.json")

	if err := runKeygen([]string{"--keystore", ksPath}); err != nil {
		t.Fatalf("keygen: %v", err)
	}
	ks, err := walletstore.Load(ksPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if err := runBackup([]string{"--keystore", ksPath, "--dest", backupPath}); err != nil {
		t.Fatalf("backup: %v", err)
	}

	// Replace the keystore with a different wallet.
	if err := runKeygen([]string{"--keystore", ksPath, "--force"}); err != nil {
		t.Fatalf("keygen --force: %v", err)
	}
	replaced, err := walletstore.Load(ksPath)
	if err != nil {
		t.Fatalf("load replaced: %v", err)
	}
	if replaced.Address == ks.Address {
		t.Fatal("the forced keygen produced the same address")
	}

	if err := runRestore([]string{"--keystore", ksPath, "--src", backupPath, "--force"}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	restored, err := walletstore.Load(ksPath)
	if err != nil {
		t.Fatalf("load restored: %v", err)
	}
	if restored.Address != ks.Address || restored.SecretKey != ks.SecretKey {
		t.Fatal("the restored keystore is not the backed-up one")
	}
}

// walletTransferFromTx rebuilds the signed request from the stored
// transaction, so a replay carries the identical nonce, timestamp and
// signature.
func walletTransferFromTx(t *testing.T, tx rewards.Transaction) *rewards.WalletTransferRequest {
	t.Helper()
	nonceStr, ok := metadataValue(tx.Metadata, "nonce")
	if !ok {
		t.Fatalf("stored transaction carries no wallet nonce")
	}
	tsStr, ok := metadataValue(tx.Metadata, "timestamp")
	if !ok {
		t.Fatalf("stored transaction carries no wallet timestamp")
	}
	nonce, err := strconv.ParseUint(nonceStr, 10, 64)
	if err != nil {
		t.Fatalf("nonce %q: %v", nonceStr, err)
	}
	timestamp, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		t.Fatalf("timestamp %q: %v", tsStr, err)
	}
	return &rewards.WalletTransferRequest{
		From:      tx.From,
		To:        tx.To,
		Amount:    tx.Amount,
		Nonce:     nonce,
		Timestamp: timestamp,
		PublicKey: tx.PublicKey,
		Signature: tx.Signature,
	}
}

func metadataValue(meta map[string]interface{}, key string) (string, bool) {
	s, ok := meta[key].(string)
	return s, ok
}

func mustKey(t *testing.T, ks *walletstore.KeyStore) *signing.KeyPair {
	t.Helper()
	key, err := ks.KeyPair()
	if err != nil {
		t.Fatalf("key pair: %v", err)
	}
	return key
}

func mustSign(t *testing.T, key *signing.KeyPair, digest [32]byte) string {
	t.Helper()
	sig, err := signing.SignHex(key, digest)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return sig
}

func postExpectingRefusal(t *testing.T, url string, body interface{}) int {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var raw bytes.Buffer
	raw.ReadFrom(resp.Body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Logf("refusal response body: %s", raw.String())
	}
	return resp.StatusCode
}
