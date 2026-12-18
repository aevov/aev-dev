// Package walletstore stores AevQoin wallet keys on disk and derives the
// address the node uses for a wallet. The derivation must match
// rewards.WalletManager.generateAddress exactly, or a CLI-created wallet
// never matches the address the node records.
package walletstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/aevov/aevovop/internal/signing"
)

// KeystorePerm is the mode for keystore and backup files: the secret key
// is inside, so nothing but the owner may read it.
const KeystorePerm os.FileMode = 0600

// KeyStore is one wallet: a BIP-340 key pair and its derived address.
type KeyStore struct {
	Address   string `json:"address"`
	PublicKey string `json:"public_key"` // x-only BIP-340 public key, hex
	SecretKey string `json:"secret_key"` // 32-byte BIP-340 secret key, hex
	CreatedAt string `json:"created_at"` // RFC3339, UTC
}

// DeriveAddress returns the node's address for a public key: "AEV" plus the
// first 40 hex characters of sha256(publicKeyHex).
func DeriveAddress(publicKeyHex string) string {
	hash := sha256.Sum256([]byte(publicKeyHex))
	return "AEV" + hex.EncodeToString(hash[:])[:40]
}

// Generate creates a fresh key pair and its keystore.
func Generate() (*KeyStore, error) {
	kp, err := signing.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("generate key pair: %w", err)
	}

	publicHex := hex.EncodeToString(kp.Public)
	return &KeyStore{
		Address:   DeriveAddress(publicHex),
		PublicKey: publicHex,
		SecretKey: hex.EncodeToString(kp.Secret),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// KeyPair decodes the stored secret key.
func (ks *KeyStore) KeyPair() (*signing.KeyPair, error) {
	return signing.KeyPairFromSecretHex(ks.SecretKey)
}

// Validate checks internal consistency: the secret key decodes, its public
// key is the stored one, and the address is the stored public key's
// derivation. A backup edited by hand fails here.
func (ks *KeyStore) Validate() error {
	if ks.SecretKey == "" || ks.PublicKey == "" || ks.Address == "" {
		return fmt.Errorf("keystore is missing address, public key or secret key")
	}

	kp, err := signing.KeyPairFromSecretHex(ks.SecretKey)
	if err != nil {
		return fmt.Errorf("secret key: %w", err)
	}
	if hex.EncodeToString(kp.Public) != ks.PublicKey {
		return fmt.Errorf("public key does not match the secret key")
	}
	if DeriveAddress(ks.PublicKey) != ks.Address {
		return fmt.Errorf("address does not match the public key")
	}
	return nil
}

// Save writes the keystore to path with owner-only permissions, creating
// parent directories.
func Save(ks *KeyStore, path string) error {
	if err := ks.Validate(); err != nil {
		return fmt.Errorf("refusing to save an invalid keystore: %w", err)
	}

	data, err := json.MarshalIndent(ks, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, KeystorePerm)
}

// Load reads and validates a keystore file.
func Load(path string) (*KeyStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var ks KeyStore
	if err := json.Unmarshal(data, &ks); err != nil {
		return nil, fmt.Errorf("keystore %s: %w", path, err)
	}
	if err := ks.Validate(); err != nil {
		return nil, fmt.Errorf("keystore %s: %w", path, err)
	}
	return &ks, nil
}
