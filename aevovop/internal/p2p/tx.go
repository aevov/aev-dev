package p2p

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/signing"
)

const (
	// TxDomainTag is the BIP-340 digest domain for relayed transactions.
	TxDomainTag = "AEVQOIN_P2P_TX_V1"
)

// Tx is a transaction relayed between nodes over aevip. Amounts and fees
// are integer base units at 6 decimals, matching the designated record.
// From and To are 20-byte AEV addresses.
type Tx struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"`
	Fee       int64  `json:"fee"`
	Nonce     uint64 `json:"nonce"`
	Memo      string `json:"memo,omitempty"`
	Signature string `json:"signature"`
	PublicKey string `json:"public_key"`
}

// TxDigest is the canonical digest signed over the transaction fields. The
// signature is not part of the digest. The same digest serves as the
// transaction hash used in mempool keys and block TxHashes.
func TxDigest(tx Tx) [32]byte {
	return signing.Digest(TxDomainTag,
		tx.From,
		tx.To,
		strconv.FormatInt(tx.Amount, 10),
		strconv.FormatInt(tx.Fee, 10),
		strconv.FormatUint(tx.Nonce, 10),
		tx.Memo,
	)
}

// TxHash returns the transaction's 32-byte hash for block inclusion.
func TxHash(tx Tx) [32]byte {
	return TxDigest(tx)
}

// SignTx signs tx with key and fills Signature and PublicKey.
func SignTx(key *signing.KeyPair, tx *Tx) error {
	if key == nil {
		return errors.New("signing key required")
	}
	digest := TxDigest(*tx)
	sig, err := signing.Sign(key, digest)
	if err != nil {
		return fmt.Errorf("sign tx: %w", err)
	}
	tx.Signature = hex.EncodeToString(sig)
	tx.PublicKey = hex.EncodeToString(key.Public)
	return nil
}

// VerifyTx checks the BIP-340 signature over the transaction fields, the
// address format of From and To, and that Amount and Fee are non-negative.
func VerifyTx(tx Tx) error {
	if err := chain.ValidateProducerAddress(tx.From); err != nil {
		return fmt.Errorf("tx from: %w", err)
	}
	if err := chain.ValidateProducerAddress(tx.To); err != nil {
		return fmt.Errorf("tx to: %w", err)
	}
	if tx.Amount < 0 {
		return errors.New("tx amount negative")
	}
	if tx.Fee < 0 {
		return errors.New("tx fee negative")
	}
	if tx.Signature == "" || tx.PublicKey == "" {
		return errors.New("tx signature missing")
	}
	return signing.VerifyHex(tx.PublicKey, TxDigest(tx), tx.Signature)
}
