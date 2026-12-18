package rewards

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
)

// WalletTxDomainTag separates wallet-signed transfer digests from the
// treasury digest tag and every other domain in the signing package.
const WalletTxDomainTag = "AEVQOIN_WALLET_TX_V1"

// WalletTransferRequest is a transfer signed by the sender's own BIP-340
// key. The node verifies that the public key derives to the sender address
// and that the signature covers the transfer fields, then executes it.
// Nonce and Timestamp are part of the signed digest; the wallet record
// carries the last accepted nonce so a replayed request is refused.
type WalletTransferRequest struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"` // base units
	Nonce     uint64 `json:"nonce"`
	Timestamp int64  `json:"timestamp"` // unix nanoseconds
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

// WalletTxDigest builds the canonical 32-byte signing message for a
// wallet-signed transfer.
func WalletTxDigest(from, to string, amount int64, nonce uint64, timestamp int64) [32]byte {
	return signing.Digest(WalletTxDomainTag,
		from,
		to,
		strconv.FormatInt(amount, 10),
		strconv.FormatUint(nonce, 10),
		strconv.FormatInt(timestamp, 10),
	)
}

// BuildSignedWalletTransfer signs a transfer with the wallet key. From is
// derived from the key; a nonce of 0 is replaced by the current time in
// nanoseconds, which also becomes the timestamp.
func BuildSignedWalletTransfer(key *signing.KeyPair, to string, amount int64, nonce uint64) (*WalletTransferRequest, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("invalid transfer amount: %d base units", amount)
	}

	publicHex := hex.EncodeToString(key.Public)
	req := &WalletTransferRequest{
		From:      walletstore.DeriveAddress(publicHex),
		To:        to,
		Amount:    amount,
		Nonce:     nonce,
		Timestamp: time.Now().UnixNano(),
		PublicKey: publicHex,
	}
	if req.Nonce == 0 {
		req.Nonce = uint64(req.Timestamp)
	}

	sig, err := signing.SignHex(key, WalletTxDigest(req.From, req.To, req.Amount, req.Nonce, req.Timestamp))
	if err != nil {
		return nil, fmt.Errorf("signing transfer: %w", err)
	}
	req.Signature = sig
	return req, nil
}

// SubmitWalletTransfer verifies a wallet-signed transfer and executes it:
// sender key derives to the sender address, the wallet is registered under
// that key, the nonce is greater than the wallet's last accepted nonce, the
// signature covers the transfer fields, then the transfer is stored and
// confirmed like any other transaction.
func (tm *TransactionManager) SubmitWalletTransfer(ctx context.Context, req *WalletTransferRequest) (*Transaction, error) {
	if req.From == "" || req.To == "" {
		return nil, fmt.Errorf("transfer needs a sender and a recipient address")
	}
	if req.From == req.To {
		return nil, fmt.Errorf("transfer recipient equals the sender")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("invalid transfer amount: %d base units", req.Amount)
	}
	if req.Signature == "" || req.PublicKey == "" {
		return nil, fmt.Errorf("transfer is unsigned")
	}
	if walletstore.DeriveAddress(req.PublicKey) != req.From {
		return nil, fmt.Errorf("public key does not derive to sender address %s", req.From)
	}

	wallet, err := tm.walletManager.GetWalletByAddress(ctx, req.From)
	if err != nil {
		return nil, fmt.Errorf("sender wallet: %w", err)
	}
	if wallet.PublicKey != req.PublicKey {
		return nil, fmt.Errorf("sender wallet is registered under a different public key")
	}
	if req.Nonce <= uint64(wallet.LastNonce) {
		return nil, fmt.Errorf("nonce %d is not greater than the wallet's last nonce %d", req.Nonce, wallet.LastNonce)
	}

	digest := WalletTxDigest(req.From, req.To, req.Amount, req.Nonce, req.Timestamp)
	if err := signing.VerifyHex(req.PublicKey, digest, req.Signature); err != nil {
		return nil, fmt.Errorf("wallet transfer signature: %w", err)
	}

	if err := tm.walletManager.UpdateLastNonce(ctx, req.From, int64(req.Nonce)); err != nil {
		return nil, err
	}

	txType := TransactionTypeTransfer
	tx := &Transaction{
		ID:        tm.generateTransactionID(req.From, req.To, req.Amount),
		Type:      txType,
		From:      req.From,
		To:        req.To,
		Amount:    req.Amount,
		Currency:  "AEV",
		Status:    TransactionStatusPending,
		Fee:       tm.calculateFee(req.Amount, txType),
		CreatedAt: time.Now(),
		Metadata: map[string]interface{}{
			"signed_by": "wallet",
			"nonce":     strconv.FormatUint(req.Nonce, 10),
			"timestamp": strconv.FormatInt(req.Timestamp, 10),
		},
		Signature: req.Signature,
		PublicKey: req.PublicKey,
	}
	tx.Hash = tm.generateTransactionHash(tx)

	if err := tm.storeTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to store transaction: %w", err)
	}
	if err := tm.ConfirmTransaction(ctx, tx.ID); err != nil {
		return nil, fmt.Errorf("failed to confirm transaction: %w", err)
	}

	confirmed, err := tm.GetTransaction(ctx, tx.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to read back transaction: %w", err)
	}
	if tm.inclusionSink != nil {
		tm.inclusionSink(confirmed)
	}
	return confirmed, nil
}

// metadataString reads a metadata field as a string. Nonce and timestamp
// are stored as decimal strings so the JSON round trip cannot lose precision
// (a nanosecond value does not survive a float64).
func metadataString(meta map[string]interface{}, key string) (string, bool) {
	if meta == nil {
		return "", false
	}
	s, ok := meta[key].(string)
	return s, ok && s != ""
}

// walletTxDigestFromTx reconstructs the wallet digest of a stored
// transaction. It fails for a transaction whose metadata does not carry the
// wallet fields, which is how a stored-field edit is caught at confirmation.
func walletTxDigestFromTx(tx *Transaction) ([32]byte, error) {
	nonceStr, ok := metadataString(tx.Metadata, "nonce")
	if !ok {
		return [32]byte{}, fmt.Errorf("transaction %s carries no wallet nonce", tx.ID)
	}
	tsStr, ok := metadataString(tx.Metadata, "timestamp")
	if !ok {
		return [32]byte{}, fmt.Errorf("transaction %s carries no wallet timestamp", tx.ID)
	}

	nonce, err := strconv.ParseUint(nonceStr, 10, 64)
	if err != nil {
		return [32]byte{}, fmt.Errorf("transaction %s nonce: %w", tx.ID, err)
	}
	timestamp, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return [32]byte{}, fmt.Errorf("transaction %s timestamp: %w", tx.ID, err)
	}

	return WalletTxDigest(tx.From, tx.To, tx.Amount, nonce, timestamp), nil
}
