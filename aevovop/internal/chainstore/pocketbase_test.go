package chainstore

import (
	"bytes"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// bootstrapApp creates a PocketBase app on a temporary data directory, runs
// Bootstrap, and applies every registered migration (the built-in PocketBase
// migrations plus the project's, including chain_blocks). It returns the app
// ready for dao reads and writes, the way apis.Serve leaves it before the
// OnBeforeServe hooks run.
func bootstrapApp(t *testing.T) *pocketbase.PocketBase {
	t.Helper()
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		DefaultDev:      false,
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	runner, err := migrate.NewRunner(app.DB(), pbmigrations.AppMigrations)
	if err != nil {
		t.Fatalf("new migration runner: %v", err)
	}
	if _, err := runner.Up(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return app
}

// testBlock builds a valid block at a height over a parent hash. The producer
// address is the genesis zero address, which ValidateProducerAddress accepts.
func testBlock(t *testing.T, height int64, parent [32]byte, ts time.Time) *chain.Block {
	t.Helper()
	b, err := chain.NewBlock(height, parent, ts, nil, chain.GenesisProducerAddress, float64(height), nil)
	if err != nil {
		t.Fatalf("NewBlock at height %d: %v", height, err)
	}
	return b
}

// TestPocketBaseStoreRoundTrip stores a genesis and several blocks and reads
// them back through LoadAll, ordered by height, with identical hashes. This
// proves the migration created the collection and the store's JSON round trip
// is exact against a real SQLite database.
func TestPocketBaseStoreRoundTrip(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	genesis := testBlock(t, 0, [32]byte{}, genesisTime)
	if err := store.Append(genesis); err != nil {
		t.Fatalf("append genesis: %v", err)
	}

	blocks := []*chain.Block{genesis}
	parent := genesis.Hash
	for h := int64(1); h <= 5; h++ {
		b := testBlock(t, h, parent, genesisTime.Add(time.Duration(h)*6*time.Second))
		if err := store.Append(b); err != nil {
			t.Fatalf("append height %d: %v", h, err)
		}
		blocks = append(blocks, b)
		parent = b.Hash
	}

	loaded, err := store.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(loaded) != len(blocks) {
		t.Fatalf("LoadAll returned %d blocks, want %d", len(loaded), len(blocks))
	}
	for i, want := range blocks {
		got := loaded[i]
		if got.Height != want.Height {
			t.Errorf("row %d height = %d, want %d", i, got.Height, want.Height)
		}
		if !bytes.Equal(got.Hash[:], want.Hash[:]) {
			t.Errorf("row %d hash %x, want %x", i, got.Hash, want.Hash)
		}
		if !got.Timestamp.Equal(want.Timestamp) {
			t.Errorf("row %d timestamp %s, want %s", i, got.Timestamp, want.Timestamp)
		}
	}
}

// TestPocketBaseStoreRefusesDuplicateHeight stores the same height twice. The
// unique index on height must refuse the second write, so a block is stored
// once.
func TestPocketBaseStoreRefusesDuplicateHeight(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	genesis := testBlock(t, 0, [32]byte{}, genesisTime)
	if err := store.Append(genesis); err != nil {
		t.Fatalf("append genesis: %v", err)
	}
	// A second block at height 0 collides on the unique height column.
	dup := testBlock(t, 0, [32]byte{0x01}, genesisTime.Add(time.Second))
	if err := store.Append(dup); err == nil {
		t.Fatalf("duplicate height accepted")
	}
}

// TestChainReplayThroughPocketBaseStore is the end-to-end persistence proof at
// the package level: a chain writes through the PocketBase store, a second
// chain replays the same store, and the tip and per-height blocks match. This
// is the in-process equivalent of the restart the deployment performs.
func TestChainReplayThroughPocketBaseStore(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	first, err := chain.NewChain(genesisTime)
	if err != nil {
		t.Fatalf("NewChain: %v", err)
	}
	if err := first.UseStore(store); err != nil {
		t.Fatalf("UseStore: %v", err)
	}

	parent := first.Tip().Hash
	for h := int64(1); h <= 7; h++ {
		b := testBlock(t, h, parent, genesisTime.Add(time.Duration(h)*6*time.Second))
		if err := first.Append(b); err != nil {
			t.Fatalf("append height %d: %v", h, err)
		}
		parent = b.Hash
	}
	wantTip := first.Tip().Hash

	second, err := chain.NewChain(genesisTime)
	if err != nil {
		t.Fatalf("NewChain for replay: %v", err)
	}
	if err := second.UseStore(store); err != nil {
		t.Fatalf("replay UseStore: %v", err)
	}
	if !bytes.Equal(second.Tip().Hash[:], wantTip[:]) {
		t.Errorf("replayed tip %x, want %x", second.Tip().Hash, wantTip)
	}
	if second.Tip().Height != 7 {
		t.Errorf("replayed tip height = %d, want 7", second.Tip().Height)
	}
	if second.FinalizedHeight() != first.FinalizedHeight() {
		t.Errorf("replayed finalized height %d, want %d", second.FinalizedHeight(), first.FinalizedHeight())
	}
	for h := int64(0); h <= 7; h++ {
		got, ok := second.Get(h)
		if !ok {
			t.Fatalf("replayed chain missing height %d", h)
		}
		want, _ := first.Get(h)
		if !bytes.Equal(got.Hash[:], want.Hash[:]) {
			t.Errorf("height %d hash mismatch after replay", h)
		}
	}
}
