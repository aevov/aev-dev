package rewards

import (
	"encoding/hex"
	"testing"

	"github.com/aevov/aevovop/internal/signing"
)

// newTestTreasury returns a generated treasury key pair for tests.
func newTestTreasury(t *testing.T) *signing.KeyPair {
	t.Helper()
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	return key
}

func sampleTransaction() *Transaction {
	return &Transaction{
		ID:       "tx_test0001",
		Type:     TransactionTypeTransfer,
		From:     "AEVaddr1",
		To:       "AEVaddr2",
		Amount:   1500000,
		Currency: "AEV",
		Status:   TransactionStatusPending,
		Hash:     "00112233",
		Fee:      15000,
	}
}

func TestSignedTransactionVerifies(t *testing.T) {
	treasury := newTestTreasury(t)
	tm := &TransactionManager{treasury: treasury}
	tx := sampleTransaction()

	sig, err := signing.SignHex(treasury, txDigest(tx))
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	tx.Signature = sig
	tx.PublicKey = hex.EncodeToString(treasury.Public)

	if err := tm.verifyTransactionSignature(tx); err != nil {
		t.Fatalf("verification of a treasury-signed transaction failed: %v", err)
	}
}

func TestTamperedAmountRejects(t *testing.T) {
	treasury := newTestTreasury(t)
	tm := &TransactionManager{treasury: treasury}
	tx := sampleTransaction()

	sig, err := signing.SignHex(treasury, txDigest(tx))
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	tx.Signature = sig
	tx.PublicKey = hex.EncodeToString(treasury.Public)

	tx.Amount++ // one base unit of tampering
	if err := tm.verifyTransactionSignature(tx); err == nil {
		t.Fatal("a transaction whose amount was edited after signing verified")
	}
}

func TestTamperedFromRejects(t *testing.T) {
	treasury := newTestTreasury(t)
	tm := &TransactionManager{treasury: treasury}
	tx := sampleTransaction()

	sig, err := signing.SignHex(treasury, txDigest(tx))
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	tx.Signature = sig
	tx.PublicKey = hex.EncodeToString(treasury.Public)

	tx.From = "AEVaddr3"
	if err := tm.verifyTransactionSignature(tx); err == nil {
		t.Fatal("a transaction whose sender was edited after signing verified")
	}
}

func TestWrongKeyRejects(t *testing.T) {
	treasury := newTestTreasury(t)
	attacker := newTestTreasury(t)
	tm := &TransactionManager{treasury: treasury}
	tx := sampleTransaction()

	// Signed under the attacker's key, presented to the node whose
	// treasury key is the configured one.
	sig, err := signing.SignHex(attacker, txDigest(tx))
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	tx.Signature = sig
	tx.PublicKey = hex.EncodeToString(attacker.Public)

	if err := tm.verifyTransactionSignature(tx); err == nil {
		t.Fatal("a transaction signed under a different key verified")
	}
}

func TestUnsignedTransactionRejectsWithTreasurySet(t *testing.T) {
	treasury := newTestTreasury(t)
	tm := &TransactionManager{treasury: treasury}
	tx := sampleTransaction()

	if err := tm.verifyTransactionSignature(tx); err == nil {
		t.Fatal("an unsigned transaction verified while the treasury key is set")
	}
}

func TestNoTreasurySkipsCheck(t *testing.T) {
	tm := &TransactionManager{}
	tx := sampleTransaction()
	if err := tm.verifyTransactionSignature(tx); err != nil {
		t.Fatalf("verification with no treasury key configured failed: %v", err)
	}
}

func TestTxDigestIsInjective(t *testing.T) {
	tx := sampleTransaction()
	base := txDigest(tx)

	other := sampleTransaction()
	other.Fee++
	if txDigest(other) == base {
		t.Fatal("transactions differing only in fee produced the same digest")
	}

	reordered := sampleTransaction()
	reordered.ID = tx.To
	reordered.To = tx.From
	if txDigest(reordered) == base {
		t.Fatal("swapped from/to fields produced the same digest")
	}
}
