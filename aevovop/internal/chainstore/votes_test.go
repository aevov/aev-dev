package chainstore

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/signing"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
)

// voteSet signs one approve vote per key over a block hash and returns the
// votes. The validator ids are labels the store does not read; the signatures
// are what the store persists and what a replay verifies.
func voteSet(t *testing.T, hash [32]byte, n int) []chain.BlockVote {
	t.Helper()
	out := make([]chain.BlockVote, 0, n)
	for i := 0; i < n; i++ {
		key, err := signing.GenerateKeyPair()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		vote, err := chain.SignBlockVote(key, hash, voteLabel(i), chain.VoteApprove)
		if err != nil {
			t.Fatalf("SignBlockVote: %v", err)
		}
		out = append(out, vote)
	}
	return out
}

func voteLabel(i int) string {
	return fmt.Sprintf("validator-%d", i+1)
}

// storedRow reads the indexed hash column of the chain_blocks row at a height,
// so a test can read the columns a vote write must leave alone.
func storedRow(t *testing.T, app *pocketbase.PocketBase, height int64) string {
	t.Helper()
	rec, err := app.Dao().FindFirstRecordByFilter(CollectionName, "height = {:h}",
		map[string]interface{}{"h": height})
	if err != nil || rec == nil {
		t.Fatalf("no stored row at height %d", height)
	}
	return rec.GetString("hash")
}

// TestPocketBaseStoreUpdateVotesRoundTrip stores a chain, rewrites the vote set
// of one height and reads it back through LoadAll: the votes come back, the
// block hash is unchanged, and the indexed height and hash columns still agree
// with the decoded block. The acceptance mutation is to skip the row rewrite;
// this test then fails on the LoadAll read.
func TestPocketBaseStoreUpdateVotesRoundTrip(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	genesis := testBlock(t, 0, [32]byte{}, genesisTime)
	if err := store.Append(genesis); err != nil {
		t.Fatalf("append genesis: %v", err)
	}
	b1 := testBlock(t, 1, genesis.Hash, genesisTime.Add(6*time.Second))
	if err := store.Append(b1); err != nil {
		t.Fatalf("append height 1: %v", err)
	}
	b2 := testBlock(t, 2, b1.Hash, genesisTime.Add(12*time.Second))
	if err := store.Append(b2); err != nil {
		t.Fatalf("append height 2: %v", err)
	}

	hashColumnBefore := storedRow(t, app, 2)
	votes := voteSet(t, b2.Hash, 3)
	withVotes := *b2
	withVotes.Votes = votes
	if err := store.UpdateVotes(&withVotes); err != nil {
		t.Fatalf("UpdateVotes: %v", err)
	}

	loaded, err := store.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(loaded) != 3 {
		t.Fatalf("LoadAll returned %d rows, want 3", len(loaded))
	}
	got := loaded[2]
	if len(got.Votes) != 3 {
		t.Fatalf("the stored height-2 row carries %d votes, want 3", len(got.Votes))
	}
	if !bytes.Equal(got.Hash[:], b2.Hash[:]) {
		t.Errorf("the stored height-2 hash is %x, want %x", got.Hash, b2.Hash)
	}
	if got := got.ApprovalCount(); got != 3 {
		t.Errorf("the stored height-2 block reports %d approvals, want 3", got)
	}
	if err := got.VerifyAllVotes(); err != nil {
		t.Errorf("a stored vote does not verify after the round trip: %v", err)
	}
	if column := storedRow(t, app, 2); column != hashColumnBefore {
		t.Errorf("the hash column changed from %s to %s when votes were written", hashColumnBefore, column)
	}
	if loaded[0].Hash != genesis.Hash || loaded[1].Hash != b1.Hash {
		t.Errorf("a row other than height 2 changed during the vote write")
	}
}

// TestPocketBaseStoreUpdateVotesRefusesAMissingHeight grades the read that
// keeps the write from inserting a row: a height with no stored block is
// refused, and no row appears.
func TestPocketBaseStoreUpdateVotesRefusesAMissingHeight(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	genesis := testBlock(t, 0, [32]byte{}, genesisTime)
	if err := store.Append(genesis); err != nil {
		t.Fatalf("append genesis: %v", err)
	}

	missing := testBlock(t, 9, genesis.Hash, genesisTime.Add(54*time.Second))
	err := store.UpdateVotes(missing)
	if err == nil || !strings.Contains(err.Error(), "no stored block at height 9") {
		t.Fatalf("UpdateVotes at an absent height = %v; want the missing-row refusal", err)
	}
	loaded, err := store.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("the refused write inserted a row: LoadAll returns %d, want 1", len(loaded))
	}
}

// TestPocketBaseStoreUpdateVotesRefusesAHashMismatch grades the guard that stops
// a vote write landing on a row it does not describe: a block whose hash
// disagrees with the stored column is refused, and the row keeps its votes.
func TestPocketBaseStoreUpdateVotesRefusesAHashMismatch(t *testing.T) {
	app := bootstrapApp(t)
	store := NewPocketBaseStore(app)

	genesisTime := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	genesis := testBlock(t, 0, [32]byte{}, genesisTime)
	if err := store.Append(genesis); err != nil {
		t.Fatalf("append genesis: %v", err)
	}
	b1 := testBlock(t, 1, genesis.Hash, genesisTime.Add(6*time.Second))
	if err := store.Append(b1); err != nil {
		t.Fatalf("append height 1: %v", err)
	}

	// First a genuine vote write, so the refusal below has a row to leave alone.
	first := *b1
	first.Votes = voteSet(t, b1.Hash, 1)
	if err := store.UpdateVotes(&first); err != nil {
		t.Fatalf("UpdateVotes: %v", err)
	}

	mismatch := first
	mismatch.Hash = [32]byte{0xee}
	err := store.UpdateVotes(&mismatch)
	if err == nil || !strings.Contains(err.Error(), "stored hash at height 1") {
		t.Fatalf("UpdateVotes with a mismatched hash = %v; want the hash refusal", err)
	}

	loaded, err := store.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	got := loaded[1]
	if len(got.Votes) != 1 {
		t.Fatalf("the refused write changed the stored vote count to %d, want 1", len(got.Votes))
	}
	if !bytes.Equal(got.Hash[:], b1.Hash[:]) {
		t.Errorf("the refused write changed the stored hash to %x", got.Hash)
	}
}

// TestChainAddVotesSurvivesPocketBaseReplay is the restart proof at the package
// level: a chain writing through the PocketBase store attaches votes to its tip,
// a second chain replays the same database and reads the votes back at that
// height with every signature verifying and the tip unchanged. This is the
// in-process form of the machine restart the deployment performs; the live run
// reads the same facts over HTTP.
func TestChainAddVotesSurvivesPocketBaseReplay(t *testing.T) {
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
	tip := first.Tip()
	wantTip := tip.Hash

	attached, err := first.AddVotes(tip.Height, voteSet(t, wantTip, 3))
	if err != nil || attached != 3 {
		t.Fatalf("AddVotes = %d, %v; want 3, nil", attached, err)
	}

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
	got, ok := second.Get(tip.Height)
	if !ok {
		t.Fatalf("the replayed chain has no height %d", tip.Height)
	}
	if len(got.Votes) != 3 {
		t.Fatalf("the replayed height %d carries %d votes, want 3", tip.Height, len(got.Votes))
	}
	if got := got.ApprovalCount(); got != 3 {
		t.Errorf("the replayed block reports %d approvals, want 3", got)
	}
	if err := got.VerifyAllVotes(); err != nil {
		t.Errorf("a replayed vote does not verify: %v", err)
	}
	h, ok := second.HeightOf(wantTip)
	if !ok || h != tip.Height {
		t.Errorf("the replayed chain resolves the voted hash to %d, %v; want %d, true", h, ok, tip.Height)
	}
}
