package chain

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/signing"
)

// TestAddVotesRefusesAnUnauthenticatedVote grades the verification the whole
// call is gated on: a vote whose signature does not verify over the block's own
// hash is refused, the block keeps no votes, and nothing is written to the
// store. The acceptance mutation is to delete the VerifyVote call; this test
// then fails because the forged vote attaches.
func TestAddVotesRefusesAnUnauthenticatedVote(t *testing.T) {
	c, store := buildPersistedChain(t, 1)
	before, _ := c.Get(1)

	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	good := signVote(t, key, before.Hash, "validator-1", VoteApprove)

	forged := good
	forged.Signature = strings.Repeat("00", signing.SignatureBytes)
	if _, err := c.AddVotes(1, []BlockVote{forged}); err == nil {
		t.Fatalf("AddVotes accepted a forged signature")
	} else if !strings.Contains(err.Error(), "validator-1") {
		t.Errorf("refusal does not name the validator: %v", err)
	}

	// A vote signed over a different block is refused here too: the digest binds
	// the hash, so a relayed vote cannot be moved to another block.
	otherBlock := buildBlock(t, c, 2, 12*time.Second, "seed-other", 1.0)
	moved := signVote(t, key, otherBlock.Hash, "validator-2", VoteApprove)
	if _, err := c.AddVotes(1, []BlockVote{moved}); err == nil {
		t.Fatalf("AddVotes accepted a vote signed over another block")
	}

	after, _ := c.Get(1)
	if len(after.Votes) != 0 {
		t.Fatalf("the refused call left %d votes on height 1", len(after.Votes))
	}
	if len(store.updatedVote) != 0 {
		t.Fatalf("the refused call wrote %d vote rows", len(store.updatedVote))
	}
	if !bytes.Equal(after.Hash[:], before.Hash[:]) {
		t.Errorf("height 1 hash changed after a refused vote")
	}
}

// TestAddVotesRefusesAMissingHeight grades the read the vote arrives against: a
// hash whose block is not on the canonical chain has no height, and attaching to
// a height that does not exist is refused rather than creating a row.
func TestAddVotesRefusesAMissingHeight(t *testing.T) {
	c, _ := buildPersistedChain(t, 2)
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tip := c.Tip()
	vote := signVote(t, key, tip.Hash, "validator-1", VoteApprove)

	if _, ok := c.HeightOf([32]byte{0xab}); ok {
		t.Fatalf("HeightOf resolved a hash that is not on the chain")
	}
	h, ok := c.HeightOf(tip.Hash)
	if !ok || h != 2 {
		t.Fatalf("HeightOf(tip) = %d, %v; want 2, true", h, ok)
	}

	if _, err := c.AddVotes(99, []BlockVote{vote}); err == nil || !strings.Contains(err.Error(), "no block at height 99") {
		t.Fatalf("AddVotes at an absent height = %v; want the missing-height refusal", err)
	}
}

// TestAddVotesKeepsOneVotePerValidator grades the duplicate rule: the first
// authenticated vote from a validator stands, and a second vote from the same id
// on the same block changes nothing, whichever decision it carries.
func TestAddVotesKeepsOneVotePerValidator(t *testing.T) {
	c, store := buildPersistedChain(t, 1)
	block, _ := c.Get(1)

	keyA, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	keyB, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	first := signVote(t, keyA, block.Hash, "validator-1", VoteApprove)
	attached, err := c.AddVotes(1, []BlockVote{first})
	if err != nil || attached != 1 {
		t.Fatalf("AddVotes = %d, %v; want 1, nil", attached, err)
	}

	// The same vote relayed again, and the same validator voting the other way,
	// both report nothing newly attached.
	again, err := c.AddVotes(1, []BlockVote{first})
	if err != nil || again != 0 {
		t.Fatalf("a relayed duplicate attached %d votes, %v; want 0, nil", again, err)
	}
	reversed := signVote(t, keyA, block.Hash, "validator-1", VoteReject)
	reversedAgain, err := c.AddVotes(1, []BlockVote{reversed})
	if err != nil || reversedAgain != 0 {
		t.Fatalf("a second vote from the same id attached %d votes, %v; want 0, nil", reversedAgain, err)
	}

	after, _ := c.Get(1)
	if len(after.Votes) != 1 {
		t.Fatalf("height 1 holds %d votes, want 1", len(after.Votes))
	}
	if after.Votes[0].Decision != VoteApprove {
		t.Fatalf("the standing vote is %q, want %q", after.Votes[0].Decision, VoteApprove)
	}
	if got := after.ApprovalCount(); got != 1 {
		t.Errorf("ApprovalCount = %d, want 1", got)
	}

	// A second validator's vote does attach, and the count follows it.
	second := signVote(t, keyB, block.Hash, "validator-2", VoteApprove)
	attached, err = c.AddVotes(1, []BlockVote{second})
	if err != nil || attached != 1 {
		t.Fatalf("the second validator's vote attached %d, %v; want 1, nil", attached, err)
	}
	if got := after.ApprovalCount(); got != 1 {
		t.Errorf("the block the caller holds reports %d approvals, want 1: a reader keeps an immutable value", got)
	}
	withBoth, _ := c.Get(1)
	if got := withBoth.ApprovalCount(); got != 2 {
		t.Errorf("ApprovalCount after both votes = %d, want 2", got)
	}
	if len(store.rows) != 2 {
		t.Fatalf("the store holds %d rows, want 2", len(store.rows))
	}
	if got := len(store.rows[1].Votes); got != 2 {
		t.Errorf("the stored height-1 row holds %d votes, want 2", got)
	}
}

// TestAddVotesPersistsAndSurvivesReplay grades the round trip: votes attached to
// a persisted block are written to the store, and a chain replayed from those
// rows carries the same votes with the same hashes. The acceptance mutation is
// to skip the store write; this test then fails on the replay read.
func TestAddVotesPersistsAndSurvivesReplay(t *testing.T) {
	c, store := buildPersistedChain(t, 3)
	keys := make([]*signing.KeyPair, 3)
	for i := range keys {
		key, err := signing.GenerateKeyPair()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		keys[i] = key
	}

	target := c.Tip()
	hashBefore := target.Hash
	votes := make([]BlockVote, 0, 3)
	for i, key := range keys {
		votes = append(votes, signVote(t, key, hashBefore, validatorIDFor(i), VoteApprove))
	}

	attached, err := c.AddVotes(target.Height, votes)
	if err != nil || attached != 3 {
		t.Fatalf("AddVotes = %d, %v; want 3, nil", attached, err)
	}
	after, _ := c.Get(target.Height)
	if after.Hash != hashBefore {
		t.Fatalf("the block hash changed when votes were attached: %x want %x", after.Hash, hashBefore)
	}
	if got := after.ApprovalCount(); got != 3 {
		t.Fatalf("ApprovalCount = %d, want 3", got)
	}
	if len(store.updatedVote) != 1 {
		t.Fatalf("the vote write was called %d times, want 1", len(store.updatedVote))
	}
	if got := len(store.rows[3].Votes); got != 3 {
		t.Fatalf("the stored row at height 3 holds %d votes, want 3", got)
	}

	// Replaying the stored rows into a fresh chain gives back the votes and the
	// same tip, and every vote still verifies.
	rebuilt := newTestChain(t)
	if err := rebuilt.UseStore(store); err != nil {
		t.Fatalf("replay: %v", err)
	}
	got, ok := rebuilt.Get(3)
	if !ok {
		t.Fatalf("the replayed chain has no height 3")
	}
	if len(got.Votes) != 3 {
		t.Fatalf("the replayed height 3 carries %d votes, want 3", len(got.Votes))
	}
	if got := got.ApprovalCount(); got != 3 {
		t.Errorf("the replayed block reports %d approvals, want 3", got)
	}
	if err := got.VerifyAllVotes(); err != nil {
		t.Errorf("a replayed vote does not verify: %v", err)
	}
	if !bytes.Equal(rebuilt.Tip().Hash[:], hashBefore[:]) {
		t.Errorf("the replayed tip is %x, want %x", rebuilt.Tip().Hash, hashBefore)
	}
	h, ok := rebuilt.HeightOf(hashBefore)
	if !ok || h != 3 {
		t.Errorf("the replayed chain resolves the voted hash to %d, %v; want 3, true", h, ok)
	}
}

// TestReplayRejectsATamperedVoteRow grades the read that protects a persisted
// vote: validateHeader runs VerifyAllVotes, so a row whose stored vote no longer
// verifies refuses the replay and the chain stays at its fresh genesis. The
// acceptance mutation is to drop VerifyAllVotes from the header check; this test
// then fails because the tampered row is accepted.
func TestReplayRejectsATamperedVoteRow(t *testing.T) {
	c, store := buildPersistedChain(t, 2)
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tip := c.Tip()
	attached, err := c.AddVotes(tip.Height, []BlockVote{signVote(t, key, tip.Hash, "validator-1", VoteApprove)})
	if err != nil || attached != 1 {
		t.Fatalf("AddVotes = %d, %v; want 1, nil", attached, err)
	}

	// Flip the stored decision: the signature binds the decision, so the row no
	// longer verifies even though its hash still recomputes.
	tampered := make([]*Block, len(store.rows))
	copy(tampered, store.rows)
	row := *tampered[len(tampered)-1]
	flipped := row.Votes[0]
	flipped.Decision = VoteReject
	row.Votes = []BlockVote{flipped}
	tampered[len(tampered)-1] = &row
	if err := validateHeader(&row); err == nil {
		t.Fatalf("a stored vote with its decision flipped still verifies")
	}

	rebuilt := newTestChain(t)
	if err := rebuilt.UseStore(&fakeStore{loaded: tampered}); err == nil {
		t.Fatalf("replay accepted a row carrying a vote that does not verify")
	}
	if rebuilt.Tip().Height != 0 {
		t.Errorf("the chain advanced to height %d after a rejected replay", rebuilt.Tip().Height)
	}

	// A vote moved to another block refuses the same way: the digest binds the
	// hash, so the stored row's votes must verify over its own hash.
	moved := make([]*Block, len(store.rows))
	copy(moved, store.rows)
	other := *moved[len(moved)-1]
	other.Votes = []BlockVote{signVote(t, key, [32]byte{0x7f}, "validator-1", VoteApprove)}
	moved[len(moved)-1] = &other
	rebuilt2 := newTestChain(t)
	if err := rebuilt2.UseStore(&fakeStore{loaded: moved}); err == nil {
		t.Fatalf("replay accepted a vote signed over a different hash")
	}
}

// TestAddVotesRefusesWhenStoreFails grades the write-ahead rule for votes: a
// failed store write refuses the attachment and the in-memory block keeps no
// votes, so a vote is never held in memory that no row describes.
func TestAddVotesRefusesWhenStoreFails(t *testing.T) {
	c, store := buildPersistedChain(t, 1)
	block, _ := c.Get(1)
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	vote := signVote(t, key, block.Hash, "validator-1", VoteApprove)

	store.failVotes = true
	if _, err := c.AddVotes(1, []BlockVote{vote}); err == nil {
		t.Fatalf("AddVotes accepted an attachment whose store write failed")
	}
	after, _ := c.Get(1)
	if len(after.Votes) != 0 {
		t.Fatalf("the refused attachment left %d votes in memory", len(after.Votes))
	}
	if c.Tip().Height != 1 {
		t.Errorf("the tip moved to height %d after a refused vote write", c.Tip().Height)
	}
	if len(store.rows) != 2 {
		t.Errorf("the store holds %d rows, want the 2 the build wrote", len(store.rows))
	}
	if got := len(store.rows[1].Votes); got != 0 {
		t.Errorf("the stored height-1 row carries %d votes, want 0", got)
	}
}

// TestAddVotesReplacesTheTipPointer grades the copy the chain holds: attaching
// votes to the tip replaces the entry, so a reader that kept the old pointer
// still sees the block without votes while Chain.Get and Tip report the votes.
func TestAddVotesReplacesTheTipPointer(t *testing.T) {
	c, _ := buildPersistedChain(t, 1)
	held := c.Tip()
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	vote := signVote(t, key, held.Hash, "validator-1", VoteApprove)

	attached, err := c.AddVotes(held.Height, []BlockVote{vote})
	if err != nil || attached != 1 {
		t.Fatalf("AddVotes = %d, %v; want 1, nil", attached, err)
	}
	if len(held.Votes) != 0 {
		t.Errorf("the pointer the caller kept reports %d votes; the entry must be replaced by a copy", len(held.Votes))
	}
	if got := c.Tip(); len(got.Votes) != 1 {
		t.Errorf("Tip reports %d votes, want 1", len(got.Votes))
	}
	if got := c.Tip().ApprovalCount(); got != 1 {
		t.Errorf("Tip ApprovalCount = %d, want 1", got)
	}
}

func validatorIDFor(i int) string {
	return fmt.Sprintf("validator-%d", i+1)
}
