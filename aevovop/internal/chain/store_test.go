package chain

import (
	"bytes"
	"errors"
	"sort"
	"testing"
	"time"
)

// fakeStore is an in-memory BlockStore for the persistence tests. It records
// every appended block and can be told to fail a write or to return a fixed
// (possibly corrupt) set of rows from LoadAll.
type fakeStore struct {
	rows        []*Block
	loaded      []*Block // when set, LoadAll returns this instead of rows
	failAppend  bool
	failVotes   bool
	appended    []*Block // every Append call, in order, for ordering reads
	updatedVote []*Block // every UpdateVotes call, in order
}

func (s *fakeStore) Append(b *Block) error {
	s.appended = append(s.appended, b)
	if s.failAppend {
		return errors.New("store write failed")
	}
	s.rows = append(s.rows, b)
	return nil
}

// UpdateVotes replaces the stored row at the block's height. A missing height is
// refused, matching the real store.
func (s *fakeStore) UpdateVotes(b *Block) error {
	s.updatedVote = append(s.updatedVote, b)
	if s.failVotes {
		return errors.New("vote write failed")
	}
	for i, row := range s.rows {
		if row.Height == b.Height {
			updated := *b
			s.rows[i] = &updated
			return nil
		}
	}
	return errors.New("no stored block at that height")
}

func (s *fakeStore) LoadAll() ([]*Block, error) {
	if s.loaded != nil {
		return s.loaded, nil
	}
	out := make([]*Block, len(s.rows))
	copy(out, s.rows)
	sort.Slice(out, func(i, j int) bool { return out[i].Height < out[j].Height })
	return out, nil
}

// buildPersistedChain builds a chain of height n on a fresh store and returns
// the chain and the store holding genesis plus every block.
func buildPersistedChain(t *testing.T, n int) (*Chain, *fakeStore) {
	t.Helper()
	c := newTestChain(t)
	store := &fakeStore{}
	if err := c.UseStore(store); err != nil {
		t.Fatalf("UseStore on empty store: %v", err)
	}
	for h := int64(1); h <= int64(n); h++ {
		b := buildBlock(t, c, h, time.Duration(h)*6*time.Second, txSeed(h), float64(h))
		if err := c.Append(b); err != nil {
			t.Fatalf("append height %d: %v", h, err)
		}
	}
	return c, store
}

// TestUseStorePersistsGenesisOnEmptyStore: attaching a store to a fresh chain
// writes the in-memory genesis so the next restart finds a height-0 row.
func TestUseStorePersistsGenesisOnEmptyStore(t *testing.T) {
	c := newTestChain(t)
	store := &fakeStore{}
	if err := c.UseStore(store); err != nil {
		t.Fatalf("UseStore: %v", err)
	}
	if len(store.rows) != 1 {
		t.Fatalf("genesis persist wrote %d rows, want 1", len(store.rows))
	}
	if store.rows[0].Height != 0 {
		t.Errorf("persisted genesis height = %d, want 0", store.rows[0].Height)
	}
	if !bytes.Equal(store.rows[0].Hash[:], c.Tip().Hash[:]) {
		t.Errorf("persisted genesis hash does not match the in-memory genesis")
	}
}

// TestUseStoreRebuildsIdenticalChain: a second chain that replays the persisted
// rows ends with the same tip, the same genesis time, and byte-identical
// blocks at every height.
func TestUseStoreRebuildsIdenticalChain(t *testing.T) {
	const n = 8
	original, store := buildPersistedChain(t, n)
	wantTip := original.Tip().Hash
	wantGenesis := testGenesis

	rebuilt := newTestChain(t)
	if err := rebuilt.UseStore(store); err != nil {
		t.Fatalf("replay UseStore: %v", err)
	}

	if !bytes.Equal(rebuilt.Tip().Hash[:], wantTip[:]) {
		t.Errorf("rebuilt tip %x, want %x", rebuilt.Tip().Hash, wantTip)
	}
	if rebuilt.Tip().Height != n {
		t.Errorf("rebuilt tip height = %d, want %d", rebuilt.Tip().Height, n)
	}
	// The genesis time is recovered from the height-0 row, so the cadence
	// reads identically to the original chain.
	for h := int64(0); h <= n; h++ {
		if !rebuilt.ExpectedTime(h).Equal(wantGenesis.Add(time.Duration(h) * 6 * time.Second)) {
			t.Errorf("rebuilt ExpectedTime(%d) = %s, want genesis+%ds", h, rebuilt.ExpectedTime(h), h*6)
		}
	}
	for h := int64(0); h <= n; h++ {
		got, ok := rebuilt.Get(h)
		if !ok {
			t.Fatalf("rebuilt chain missing height %d", h)
		}
		want, _ := original.Get(h)
		if !bytes.Equal(got.Hash[:], want.Hash[:]) {
			t.Errorf("height %d hash %x, want %x", h, got.Hash, want.Hash)
		}
		if got.Height != want.Height || !got.Timestamp.Equal(want.Timestamp) {
			t.Errorf("height %d fields differ after replay", h)
		}
	}
	if rebuilt.FinalizedHeight() != original.FinalizedHeight() {
		t.Errorf("rebuilt finalized height %d, want %d", rebuilt.FinalizedHeight(), original.FinalizedHeight())
	}
}

// TestAppendPersistsBeforeAdvancingMemory: a successful append writes the row
// and advances the tip; the store holds the block. This is the write-ahead
// contract: a block only joins memory once it is persisted.
func TestAppendPersistsBeforeAdvancingMemory(t *testing.T) {
	c := newTestChain(t)
	store := &fakeStore{}
	if err := c.UseStore(store); err != nil {
		t.Fatalf("UseStore: %v", err)
	}
	before := len(store.rows)

	b := buildBlock(t, c, 1, 6*time.Second, "write-ahead", 2.0)
	if err := c.Append(b); err != nil {
		t.Fatalf("append: %v", err)
	}
	if len(store.rows) != before+1 {
		t.Fatalf("append wrote %d rows, want %d", len(store.rows), before+1)
	}
	if !bytes.Equal(store.rows[len(store.rows)-1].Hash[:], b.Hash[:]) {
		t.Errorf("stored block does not match the appended block")
	}
	if c.Tip().Hash != b.Hash {
		t.Errorf("tip did not advance to the appended block")
	}
}

// TestAppendRefusesBlockWhenStoreFails: when the store write fails the block
// is refused and the in-memory chain does not advance. If memory advanced
// before persistence, a failed write would leave a block in memory that no
// store row describes; this test proves that cannot happen.
func TestAppendRefusesBlockWhenStoreFails(t *testing.T) {
	c := newTestChain(t)
	store := &fakeStore{}
	if err := c.UseStore(store); err != nil {
		t.Fatalf("UseStore: %v", err)
	}
	tipBefore := c.Tip().Hash
	heightBefore := c.Tip().Height

	store.failAppend = true
	b := buildBlock(t, c, 1, 6*time.Second, "will-fail", 1.0)
	if err := c.Append(b); err == nil {
		t.Fatalf("append with a failing store accepted the block")
	}
	if c.Tip().Hash != tipBefore || c.Tip().Height != heightBefore {
		t.Errorf("tip advanced (%d %x) despite the failed store write", c.Tip().Height, c.Tip().Hash)
	}
	if _, ok := c.Get(1); ok {
		t.Errorf("height 1 is in memory despite the failed store write")
	}
}

// TestReplayRejectsCorruptRow: a persisted row whose stated hash does not
// recompute is refused, and the chain keeps its prior in-memory state.
func TestReplayRejectsCorruptRow(t *testing.T) {
	_, store := buildPersistedChain(t, 3)
	corrupt := make([]*Block, len(store.rows))
	copy(corrupt, store.rows)
	// Tamper with the last block's merkle root so the header no longer
	// recomputes.
	tampered := *corrupt[len(corrupt)-1]
	tampered.MerkleRoot = [32]byte{0xee}
	corrupt[len(corrupt)-1] = &tampered

	rebuilt := newTestChain(t)
	err := rebuilt.UseStore(&fakeStore{loaded: corrupt})
	if err == nil {
		t.Fatalf("replay accepted a row whose merkle root does not recompute")
	}
	// The rejected replay leaves the chain at its fresh genesis.
	if rebuilt.Tip().Height != 0 {
		t.Errorf("chain advanced to height %d after a rejected replay", rebuilt.Tip().Height)
	}
}

// TestReplayRejectsChainNotStartingAtZero: persisted rows must begin at the
// genesis height. A store whose first row is height 1 is refused.
func TestReplayRejectsChainNotStartingAtZero(t *testing.T) {
	_, store := buildPersistedChain(t, 2)
	// Drop the genesis row so the first persisted row is height 1.
	withoutGenesis := store.rows[1:]

	rebuilt := newTestChain(t)
	if err := rebuilt.UseStore(&fakeStore{loaded: withoutGenesis}); err == nil {
		t.Fatalf("replay accepted a chain that does not start at height 0")
	}
}

// TestReplayRejectsHeightSkip: a row that is internally consistent (its digest
// recomputes) but whose height does not follow the previous row is refused by
// the explicit height-link guard. The block is built at height 3 over the
// height-1 tip, so it skips height 2 while remaining valid on its own.
func TestReplayRejectsHeightSkip(t *testing.T) {
	c := newTestChain(t)
	store := &fakeStore{}
	if err := c.UseStore(store); err != nil {
		t.Fatalf("UseStore: %v", err)
	}
	b1 := buildBlock(t, c, 1, 6*time.Second, txSeed(1), 1.0)
	if err := c.Append(b1); err != nil {
		t.Fatalf("append height 1: %v", err)
	}
	// A valid block at height 3 whose parent is the height-1 tip: it skips
	// height 2 but its own digest is consistent.
	b3 := buildBlock(t, c, 3, 18*time.Second, "skip", 1.0)

	rows := []*Block{store.rows[0], b1, b3} // genesis(0), height 1, height 3
	rebuilt := newTestChain(t)
	if err := rebuilt.UseStore(&fakeStore{loaded: rows}); err == nil {
		t.Fatalf("replay accepted a persisted chain that skips a height")
	}
}

// TestAppendWithoutStoreStaysInMemory: with no store attached, Append behaves
// exactly as before persistence — the block joins memory and nothing is
// written anywhere. This guards the default path the existing suite uses.
func TestAppendWithoutStoreStaysInMemory(t *testing.T) {
	c := newTestChain(t)
	b := buildBlock(t, c, 1, 6*time.Second, "no-store", 1.0)
	if err := c.Append(b); err != nil {
		t.Fatalf("append without a store: %v", err)
	}
	if c.Tip().Hash != b.Hash {
		t.Errorf("tip did not advance without a store")
	}
	if c.store != nil {
		t.Errorf("a store was attached unexpectedly")
	}
}
