package validatorstore

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/walletstore"
)

// TestValidatorIDDerivesFromThePublicKey grades the identity derivation: the id
// is the same every time for one key, different for two keys, and shaped as
// "val_" plus 32 hexadecimal characters. The id travels in every vote, so a
// derivation that changed would strand the votes already cast.
func TestValidatorIDDerivesFromThePublicKey(t *testing.T) {
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := ValidatorID(ks.PublicKey)
	if !strings.HasPrefix(id, "val_") {
		t.Fatalf("validator id %q does not carry the val_ prefix", id)
	}
	suffix := strings.TrimPrefix(id, "val_")
	if len(suffix) != 32 {
		t.Fatalf("validator id suffix is %d characters, want 32", len(suffix))
	}
	if _, err := hex.DecodeString(suffix); err != nil {
		t.Fatalf("validator id suffix is not hexadecimal: %v", err)
	}
	if again := ValidatorID(ks.PublicKey); again != id {
		t.Fatalf("the derivation is not stable: %s then %s", id, again)
	}

	other, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	otherID := ValidatorID(other.PublicKey)
	if otherID == id {
		t.Fatalf("two different keys derive the same id %s", id)
	}
	if strings.Contains(id, ks.SecretKey) {
		t.Fatalf("the validator id carries part of the secret key")
	}
}

// TestSaveLoadRoundTripKeepsTheVotingKey writes one keystore and reads it back:
// the public key, the secret and the address survive, and the key it returns
// signs a vote that verifies over a block hash. This is the custody path a node
// uses after a restart, when the keystore is the only copy of the voting key.
func TestSaveLoadRoundTripKeepsTheVotingKey(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if store.Dir() != dir {
		t.Fatalf("Dir = %s, want %s", store.Dir(), dir)
	}

	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := ValidatorID(ks.PublicKey)
	if want := filepath.Join(dir, id+KeystoreExt); store.Path(id) != want {
		t.Fatalf("Path = %s, want %s", store.Path(id), want)
	}
	if err := store.Save(id, ks); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := store.Load(id)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.PublicKey != ks.PublicKey || loaded.SecretKey != ks.SecretKey || loaded.Address != ks.Address {
		t.Fatalf("the loaded keystore does not match what was saved")
	}

	pair, err := loaded.KeyPair()
	if err != nil {
		t.Fatalf("KeyPair: %v", err)
	}
	hash := [32]byte{9, 8, 7}
	vote, err := chain.SignBlockVote(pair, hash, id, chain.VoteApprove)
	if err != nil {
		t.Fatalf("SignBlockVote: %v", err)
	}
	if err := chain.VerifyVote(hash, vote); err != nil {
		t.Fatalf("the restored key does not sign a verifiable vote: %v", err)
	}
	if vote.ValidatorID != id {
		t.Fatalf("the vote carries validator id %s, want %s", vote.ValidatorID, id)
	}
}

// TestSaveRefusesAnIdThatIsNotTheDerivation grades the guard that keeps a file
// from being named after a key it does not hold: an id that is not the
// derivation of the keystore's public key is refused, a nil keystore is refused,
// and neither leaves a file behind for List to read.
func TestSaveRefusesAnIdThatIsNotTheDerivation(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	wrong := "val_" + strings.Repeat("a", 32)
	if err := store.Save(wrong, ks); err == nil || !strings.Contains(err.Error(), "does not derive from public key") {
		t.Fatalf("Save under an unrelated id = %v; want the derivation refusal", err)
	}
	if err := store.Save(ValidatorID(ks.PublicKey), nil); err == nil || !strings.Contains(err.Error(), "keystore is nil") {
		t.Fatalf("Save with a nil keystore = %v; want the nil refusal", err)
	}
	if ids := store.List(); len(ids) != 0 {
		t.Fatalf("the refused writes left %d keystores: %v", len(ids), ids)
	}
}

// TestKeystoreFileIsOwnerOnly grades the file mode the custody pattern rests on:
// the keystore file is 0600 and its directory 0700, and the secret is in the
// file rather than anywhere a database read would return.
func TestKeystoreFileIsOwnerOnly(t *testing.T) {
	// The directory does not exist yet, so NewStore creates it and the mode read
	// below is the mode it chose rather than the mode a caller brought with it.
	dir := filepath.Join(t.TempDir(), "validators")
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := ValidatorID(ks.PublicKey)
	if err := store.Save(id, ks); err != nil {
		t.Fatalf("Save: %v", err)
	}

	fileInfo, err := os.Stat(store.Path(id))
	if err != nil {
		t.Fatalf("stat keystore: %v", err)
	}
	if perm := fileInfo.Mode().Perm(); perm != walletstore.KeystorePerm {
		t.Errorf("keystore file mode = %o, want %o", perm, walletstore.KeystorePerm)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat keystore directory: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != os.FileMode(0700) {
		t.Errorf("keystore directory mode = %o, want 0700", perm)
	}

	raw, err := os.ReadFile(store.Path(id))
	if err != nil {
		t.Fatalf("read keystore: %v", err)
	}
	if !strings.Contains(string(raw), ks.SecretKey) {
		t.Errorf("the keystore file does not hold the secret key")
	}
	if !strings.Contains(string(raw), ks.PublicKey) {
		t.Errorf("the keystore file does not hold the public key")
	}
}

// TestListSortsAndSkipsFilesItCannotUse grades the read a node makes at start:
// the ids it holds, sorted, and nothing reported for a file that does not decode
// or that is named after a different key. One unreadable keystore must not stop
// the node voting for the others.
func TestListSortsAndSkipsFilesItCannotUse(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	ids := make([]string, 0, 3)
	for i := 0; i < 3; i++ {
		ks, err := walletstore.Generate()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		id := ValidatorID(ks.PublicKey)
		if err := store.Save(id, ks); err != nil {
			t.Fatalf("Save: %v", err)
		}
		ids = append(ids, id)
	}

	got := store.List()
	if len(got) != 3 {
		t.Fatalf("List returned %d ids, want 3: %v", len(got), got)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] > got[i] {
			t.Fatalf("List is not sorted: %v", got)
		}
	}
	want := append([]string(nil), ids...)
	sort.Strings(want)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("List = %v, want the sorted ids %v", got, want)
		}
	}

	// A file that does not decode.
	if err := os.WriteFile(filepath.Join(dir, "val_"+strings.Repeat("c", 32)+KeystoreExt), []byte("not a keystore"), 0600); err != nil {
		t.Fatalf("write junk keystore: %v", err)
	}
	// A keystore that loads but sits under a file name that is not its own id:
	// List takes the id from the file name and refuses it when that id is not the
	// derivation of the public key inside the file.
	renamed, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	rawRenamed, err := json.Marshal(renamed)
	if err != nil {
		t.Fatalf("marshal keystore: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "val_"+strings.Repeat("d", 32)+KeystoreExt), rawRenamed, 0600); err != nil {
		t.Fatalf("write misnamed keystore: %v", err)
	}
	// A file with another extension, and a directory.
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("backup instructions"), 0600); err != nil {
		t.Fatalf("write notes: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "val_"+strings.Repeat("e", 32)+KeystoreExt), 0700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	after := store.List()
	if len(after) != 3 {
		t.Fatalf("List returned %d ids after the unreadable files, want 3: %v", len(after), after)
	}
	for i := range want {
		if after[i] != want[i] {
			t.Fatalf("List = %v after the unreadable files, want %v", after, want)
		}
	}
}

// TestStoreFromEnvReadsTheNamedDirectory grades the environment read main.go
// uses, and the default: a named directory is the store's directory, and with
// the variable unset the store creates pb_data/validators under the working
// directory. The default case runs inside a temporary working directory, so the
// test writes no file inside the repository.
func TestStoreFromEnvReadsTheNamedDirectory(t *testing.T) {
	named := t.TempDir()
	t.Setenv(DirEnv, named)
	store, err := StoreFromEnv()
	if err != nil {
		t.Fatalf("StoreFromEnv: %v", err)
	}
	if store.Dir() != named {
		t.Fatalf("Dir = %s, want the named %s", store.Dir(), named)
	}

	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
	cwd := t.TempDir()
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Setenv(DirEnv, "")
	store, err = StoreFromEnv()
	if err != nil {
		t.Fatalf("StoreFromEnv with the variable unset: %v", err)
	}
	if store.Dir() != DefaultDir {
		t.Fatalf("Dir = %s, want the default %s", store.Dir(), DefaultDir)
	}
	created := filepath.Join(cwd, DefaultDir)
	if info, err := os.Stat(created); err != nil {
		t.Fatalf("the default keystore directory was not created under the working directory: %v", err)
	} else if !info.IsDir() {
		t.Fatalf("%s is not a directory", created)
	}

	// A keystore saved through the default store survives a second store over the
	// same directory, which is the restart read.
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := ValidatorID(ks.PublicKey)
	if err := store.Save(id, ks); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reopened, err := NewStore(created)
	if err != nil {
		t.Fatalf("NewStore over the default directory: %v", err)
	}
	ids := reopened.List()
	if len(ids) != 1 || ids[0] != id {
		t.Fatalf("the reopened store lists %v, want [%s]", ids, id)
	}
}
