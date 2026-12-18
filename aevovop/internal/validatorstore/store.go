// Package validatorstore holds the BIP-340 keys a node casts block votes
// with. Secrets follow the custody pattern the repository already uses for the
// node-held wallet: a 0600 keystore file under the node's data directory,
// never a database column. The database carries public material only, so no
// read of the validator set can expose a secret.
package validatorstore

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
)

// IdentityTag separates the validator identity derivation from every other
// digest in the signing package.
const IdentityTag = "AEVQOIN_VALIDATOR_ID_V1"

// DirEnv names the keystore directory. The default sits under pb_data so the
// deployment volume persists the keys across restarts.
const DirEnv = "AEVQOIN_VALIDATOR_KEYSTORE_DIR"

// DefaultDir is the keystore directory when the environment does not set one.
const DefaultDir = "pb_data/validators"

// KeystoreExt is the file extension of one validator keystore.
const KeystoreExt = ".json"

// ValidatorID returns the stable identity of a validator key: "val_" plus the
// first 32 hex characters of the domain-separated digest of its public key.
// The id travels in every vote the validator casts, and a vote whose id is not
// the derivation of its own public key is refused by the registry, so an id
// cannot be moved to another key.
func ValidatorID(publicKeyHex string) string {
	digest := signing.Digest(IdentityTag, publicKeyHex)
	return "val_" + hex.EncodeToString(digest[:])[:32]
}

// Store reads and writes validator keystores in one directory.
type Store struct {
	dir string
}

// NewStore returns a store over dir, creating the directory when it is absent.
func NewStore(dir string) (*Store, error) {
	if dir == "" {
		dir = DefaultDir
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("validator keystore directory %s: %w", dir, err)
	}
	return &Store{dir: dir}, nil
}

// StoreFromEnv returns a store over the directory the environment names, or
// the default.
func StoreFromEnv() (*Store, error) {
	return NewStore(os.Getenv(DirEnv))
}

// Dir returns the keystore directory.
func (s *Store) Dir() string { return s.dir }

// Path returns the file holding one validator's keystore.
func (s *Store) Path(validatorID string) string {
	return filepath.Join(s.dir, validatorID+KeystoreExt)
}

// Save writes one validator keystore. The id must be the derivation of the
// keystore's public key, so a file can never be named after a different key.
func (s *Store) Save(validatorID string, ks *walletstore.KeyStore) error {
	if ks == nil {
		return fmt.Errorf("keystore is nil")
	}
	if want := ValidatorID(ks.PublicKey); want != validatorID {
		return fmt.Errorf("validator id %s does not derive from public key %s (want %s)",
			validatorID, ks.PublicKey, want)
	}
	return walletstore.Save(ks, s.Path(validatorID))
}

// Load reads and validates one validator keystore.
func (s *Store) Load(validatorID string) (*walletstore.KeyStore, error) {
	ks, err := walletstore.Load(s.Path(validatorID))
	if err != nil {
		return nil, fmt.Errorf("validator keystore %s: %w", validatorID, err)
	}
	return ks, nil
}

// List returns the validator ids this node holds keys for, sorted. A file that
// does not decode is skipped: an unreadable keystore means the node cannot vote
// for that validator, and it does not stop the node from voting for the others.
func (s *Store) List() []string {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), KeystoreExt) {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), KeystoreExt)
		if ks, err := s.Load(id); err == nil && ValidatorID(ks.PublicKey) == id {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}
