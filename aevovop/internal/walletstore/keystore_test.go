package walletstore

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateProducesValidKeystore(t *testing.T) {
	ks, err := Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if err := ks.Validate(); err != nil {
		t.Fatalf("generated keystore is invalid: %v", err)
	}

	if !strings.HasPrefix(ks.Address, "AEV") || len(ks.Address) != 43 {
		t.Fatalf("address %q is not AEV plus 40 hex characters", ks.Address)
	}
	if _, err := hex.DecodeString(ks.Address[3:]); err != nil {
		t.Fatalf("address suffix is not hex: %v", err)
	}
	if len(ks.SecretKey) != 64 {
		t.Fatalf("secret key is %d hex characters, want 64", len(ks.SecretKey))
	}

	key, err := ks.KeyPair()
	if err != nil {
		t.Fatalf("KeyPair: %v", err)
	}
	if hex.EncodeToString(key.Public) != ks.PublicKey {
		t.Fatal("decoded public key does not match the stored one")
	}
}

func TestSaveLoadRoundTripAndPermissions(t *testing.T) {
	ks, err := Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	path := filepath.Join(t.TempDir(), "nested", "wallet.json")
	if err := Save(ks, path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != KeystorePerm {
		t.Fatalf("keystore mode is %o, want %o", info.Mode().Perm(), KeystorePerm)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Address != ks.Address || loaded.PublicKey != ks.PublicKey || loaded.SecretKey != ks.SecretKey {
		t.Fatal("loaded keystore differs from the saved one")
	}
}

func TestValidateRejectsTamperedKeystore(t *testing.T) {
	ks, err := Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	t.Run("edited address", func(t *testing.T) {
		bad := *ks
		bad.Address = "AEV" + strings.Repeat("0", 40)
		if err := bad.Validate(); err == nil {
			t.Fatal("a keystore whose address was edited passed validation")
		}
	})

	t.Run("edited public key", func(t *testing.T) {
		bad := *ks
		bad.PublicKey = strings.Repeat("ab", 32)
		if err := bad.Validate(); err == nil {
			t.Fatal("a keystore whose public key was edited passed validation")
		}
	})

	t.Run("empty secret", func(t *testing.T) {
		bad := *ks
		bad.SecretKey = ""
		if err := bad.Validate(); err == nil {
			t.Fatal("a keystore with no secret key passed validation")
		}
	})

	t.Run("Save refuses an invalid keystore", func(t *testing.T) {
		bad := *ks
		bad.Address = "AEVdeadbeef"
		path := filepath.Join(t.TempDir(), "wallet.json")
		if err := Save(&bad, path); err == nil {
			t.Fatal("Save wrote an invalid keystore")
		}
		if _, err := os.Stat(path); err == nil {
			t.Fatal("the refused keystore file exists")
		}
	})
}

func TestLoadRejectsGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := os.WriteFile(path, []byte("{not json"), KeystorePerm); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted a non-JSON keystore")
	}

	var ks KeyStore
	if err := json.Unmarshal([]byte(`{"address":"AEVabc"}`), &ks); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := ks.Validate(); err == nil {
		t.Fatal("an empty keystore passed validation")
	}
}
