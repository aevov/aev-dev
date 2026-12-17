package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/signing"
)

var testGenesis = time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)

func newTestChain(t *testing.T) *Chain {
	t.Helper()
	c, err := NewChain(testGenesis)
	if err != nil {
		t.Fatalf("NewChain: %v", err)
	}
	return c
}

func txHash(seed string) [32]byte {
	return sha256.Sum256([]byte(seed))
}

func producerAddress(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	return "AEV" + hex.EncodeToString(sum[:])[:40]
}

func buildBlock(t *testing.T, c *Chain, height int64, offset time.Duration, seed string, score float64) *Block {
	t.Helper()
	b, err := NewBlock(height, c.Tip().Hash, testGenesis.Add(offset), [][32]byte{txHash(seed)}, producerAddress(seed), score, nil)
	if err != nil {
		t.Fatalf("NewBlock: %v", err)
	}
	return b
}

func signVote(t *testing.T, key *signing.KeyPair, hash [32]byte, validatorID, decision string) BlockVote {
	t.Helper()
	v, err := SignBlockVote(key, hash, validatorID, decision)
	if err != nil {
		t.Fatalf("SignBlockVote: %v", err)
	}
	return v
}

func TestDefaultConfigMatchesRecord(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.BlockInterval != 6*time.Second {
		t.Errorf("BlockInterval = %v, want 6s (record section 2)", cfg.BlockInterval)
	}
	if cfg.EpochLength != 100800 {
		t.Errorf("EpochLength = %d, want 100800", cfg.EpochLength)
	}
	if cfg.FinalityDepth != 6 {
		t.Errorf("FinalityDepth = %d, want 6 (finality at 6 blocks)", cfg.FinalityDepth)
	}
	if cfg.MinValidators != 3 || cfg.MaxValidators != 21 {
		t.Errorf("validator bounds = %d..%d, want 3..21", cfg.MinValidators, cfg.MaxValidators)
	}
	if cfg.MinReputation != 30.0 {
		t.Errorf("MinReputation = %g, want 30.0", cfg.MinReputation)
	}
}

func TestMerkleRootKnownValues(t *testing.T) {
	if got := MerkleRoot(nil); got != ([32]byte{}) {
		t.Errorf("empty root = %x, want 32 zero bytes", got)
	}
	single := txHash("a")
	if got := MerkleRoot([][32]byte{single}); got != single {
		t.Errorf("single-tx root = %x, want the tx hash", got)
	}
	h1, h2, h3 := txHash("a"), txHash("b"), txHash("c")
	var pair [64]byte
	copy(pair[:32], h1[:])
	copy(pair[32:], h2[:])
	wantTwo := sha256.Sum256(pair[:])
	if got := MerkleRoot([][32]byte{h1, h2}); got != wantTwo {
		t.Errorf("two-tx root = %x, want %x", got, wantTwo)
	}
	copy(pair[:32], wantTwo[:])
	copy(pair[32:], wantTwo[:])
	// The odd third node pairs with itself at the first level, then the two
	// level-1 nodes pair at the root.
	copy(pair[:32], h3[:])
	copy(pair[32:], h3[:])
	dup := sha256.Sum256(pair[:])
	copy(pair[:32], wantTwo[:])
	copy(pair[32:], dup[:])
	wantThree := sha256.Sum256(pair[:])
	if got := MerkleRoot([][32]byte{h1, h2, h3}); got != wantThree {
		t.Errorf("three-tx root = %x, want %x (odd node duplicated)", got, wantThree)
	}
}

func TestBlockHashDeterministicAndTamperEvident(t *testing.T) {
	a := buildBlock(t, newTestChain(t), 1, 6*time.Second, "seed-x", 12.5)
	b := buildBlock(t, newTestChain(t), 1, 6*time.Second, "seed-x", 12.5)
	if a.Hash != b.Hash {
		t.Fatalf("identical headers hashed differently: %x vs %x", a.Hash, b.Hash)
	}
	tampered := buildBlock(t, newTestChain(t), 1, 6*time.Second, "seed-x", 12.6)
	if a.Hash == tampered.Hash {
		t.Errorf("contribution score change did not change the hash")
	}
	tamperedTx := buildBlock(t, newTestChain(t), 1, 6*time.Second, "seed-y", 12.5)
	if a.Hash == tamperedTx.Hash {
		t.Errorf("transaction change did not change the hash")
	}
	if coord := OduCoordinate(a.Hash); coord != int(a.Hash[31]) || coord < 0 || coord >= OduCoordinateCount {
		t.Errorf("Odu coordinate %d out of range or not the final hash byte", coord)
	}
}

func TestProducerAddressValidation(t *testing.T) {
	if err := ValidateProducerAddress(producerAddress("ok")); err != nil {
		t.Errorf("valid address rejected: %v", err)
	}
	if err := ValidateProducerAddress("AQV" + hex.EncodeToString(make([]byte, 20))); err == nil {
		t.Errorf("wrong prefix accepted")
	}
	if err := ValidateProducerAddress("AEV" + hex.EncodeToString(make([]byte, 19))); err == nil {
		t.Errorf("19-byte address accepted")
	}
	if err := ValidateProducerAddress("AEV" + strings.Repeat("z", 40)); err == nil {
		t.Errorf("non-hex address accepted")
	}
}

func TestBlockVotesVerifyAndBind(t *testing.T) {
	c := newTestChain(t)
	b := buildBlock(t, c, 1, 6*time.Second, "seed-v", 1.0)

	keyA, _ := signing.GenerateKeyPair()
	keyB, _ := signing.GenerateKeyPair()

	good := signVote(t, keyA, b.Hash, "validator-1", VoteApprove)
	if err := VerifyVote(b.Hash, good); err != nil {
		t.Errorf("authentic vote rejected: %v", err)
	}

	// The same decision signed by a different key is a different vote.
	other := signVote(t, keyB, b.Hash, "validator-1", VoteApprove)
	if err := VerifyVote(b.Hash, other); err != nil {
		t.Errorf("second key's vote rejected: %v", err)
	}

	tampered := good
	tampered.Decision = VoteReject
	if err := VerifyVote(b.Hash, tampered); err == nil {
		t.Errorf("tampered decision accepted")
	}

	forged := good
	forged.Signature = strings.Repeat("00", signing.SignatureBytes)
	if err := VerifyVote(b.Hash, forged); err == nil {
		t.Errorf("forged signature accepted")
	}

	// A vote signed over one block does not verify over another.
	otherBlock := buildBlock(t, c, 1, 12*time.Second, "seed-w", 1.0)
	if err := VerifyVote(otherBlock.Hash, good); err == nil {
		t.Errorf("vote moved to another block accepted")
	}

	b.Votes = []BlockVote{good}
	if got := b.ApprovalCount(); got != 1 {
		t.Errorf("ApprovalCount = %d, want 1", got)
	}
	b.Votes = append(b.Votes, tampered)
	if got := b.ApprovalCount(); got != 1 {
		t.Errorf("ApprovalCount with an unauthenticated vote = %d, want 1", got)
	}
}

func TestAppendValidatesAndAdvances(t *testing.T) {
	c := newTestChain(t)
	key, _ := signing.GenerateKeyPair()

	b := buildBlock(t, c, 1, 6*time.Second, "seed-append", 3.0)
	b.Votes = []BlockVote{signVote(t, key, b.Hash, "validator-1", VoteApprove)}
	if err := c.Append(b); err != nil {
		t.Fatalf("valid append rejected: %v", err)
	}
	if c.Tip().Hash != b.Hash || c.Tip().Height != 1 {
		t.Fatalf("tip did not advance: %d %x", c.Tip().Height, c.Tip().Hash)
	}

	wrongParent := buildBlock(t, c, 2, 12*time.Second, "seed-parent", 1.0)
	wrongParent.ParentHash = [32]byte{0xff}
	if err := c.Append(wrongParent); err == nil {
		t.Errorf("wrong parent hash accepted")
	}

	wrongHeight2 := buildBlock(t, c, 5, 18*time.Second, "seed-height", 1.0)
	if err := c.Append(wrongHeight2); err == nil {
		t.Errorf("height skipping the tip accepted")
	}

	backdated := buildBlock(t, c, 2, 3*time.Second, "seed-time", 1.0)
	if err := c.Append(backdated); err == nil {
		t.Errorf("timestamp before the tip accepted")
	}

	tamperedRoot := buildBlock(t, c, 2, 12*time.Second, "seed-root", 1.0)
	tamperedRoot.MerkleRoot = [32]byte{0xee}
	if err := c.Append(tamperedRoot); err == nil {
		t.Errorf("stated merkle root that does not recompute accepted")
	}

	badVote := buildBlock(t, c, 2, 12*time.Second, "seed-badvote", 1.0)
	forged := signVote(t, key, badVote.Hash, "validator-1", VoteApprove)
	forged.Signature = strings.Repeat("11", signing.SignatureBytes)
	badVote.Votes = []BlockVote{forged}
	if err := c.Append(badVote); err == nil {
		t.Errorf("block with an unauthenticated vote accepted")
	}
}

func TestFinalityRule(t *testing.T) {
	c := newTestChain(t)
	for h := int64(1); h <= 8; h++ {
		b := buildBlock(t, c, h, time.Duration(h)*6*time.Second, txSeed(h), 1.0)
		if err := c.Append(b); err != nil {
			t.Fatalf("append height %d: %v", h, err)
		}
	}
	if got := c.FinalizedHeight(); got != 2 {
		t.Errorf("FinalizedHeight with tip 8 = %d, want 2", got)
	}
	for h := int64(0); h <= 2; h++ {
		if !c.IsFinal(h) {
			t.Errorf("height %d should be final", h)
		}
	}
	for h := int64(3); h <= 8; h++ {
		if c.IsFinal(h) {
			t.Errorf("height %d should not be final at tip 8", h)
		}
	}
}

func txSeed(h int64) string {
	return "seed-block-" + strconv.FormatInt(h, 10)
}

// TestCompetingBlocksResolveDeterministically is the acceptance test for
// unit 3: two competing blocks at the same height resolve by the finality
// rule deterministically.
func TestCompetingBlocksResolveDeterministically(t *testing.T) {
	c := newTestChain(t)
	keys := make([]*signing.KeyPair, 4)
	for i := range keys {
		keys[i], _ = signing.GenerateKeyPair()
	}

	// Two blocks at height 1 over the same parent, differing in their
	// transaction set.
	blockA := buildBlock(t, c, 1, 6*time.Second, "competing-a", 5.0)
	blockB := buildBlock(t, c, 1, 6*time.Second, "competing-b", 7.0)
	if bytes.Equal(blockA.Hash[:], blockB.Hash[:]) {
		t.Fatal("competing blocks collided on the same hash")
	}

	// Block A carries three verified approvals, block B one.
	blockA.Votes = []BlockVote{
		signVote(t, keys[0], blockA.Hash, "v1", VoteApprove),
		signVote(t, keys[1], blockA.Hash, "v2", VoteApprove),
		signVote(t, keys[2], blockA.Hash, "v3", VoteApprove),
	}
	blockB.Votes = []BlockVote{
		signVote(t, keys[3], blockB.Hash, "v4", VoteApprove),
	}

	// More verified approvals wins, in both argument orders and on every
	// repeated run.
	for i := 0; i < 50; i++ {
		first, second := blockA, blockB
		if i%2 == 1 {
			first, second = second, blockA
		}
		winner, err := c.Resolve(1, []*Block{first, second})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if winner.Hash != blockA.Hash {
			t.Fatalf("run %d: winner %x, want block A %x", i, winner.Hash, blockA.Hash)
		}
	}

	// With equal approvals the tie falls to the lexicographically smaller
	// block hash, still in both argument orders.
	unvotedA := buildBlock(t, c, 1, 6*time.Second, "tie-a", 1.0)
	unvotedB := buildBlock(t, c, 1, 6*time.Second, "tie-b", 1.0)
	wantTie := unvotedA
	if bytes.Compare(unvotedB.Hash[:], unvotedA.Hash[:]) < 0 {
		wantTie = unvotedB
	}
	for _, order := range [][]*Block{{unvotedA, unvotedB}, {unvotedB, unvotedA}} {
		winner, err := c.Resolve(1, order)
		if err != nil {
			t.Fatalf("Resolve tie: %v", err)
		}
		if winner.Hash != wantTie.Hash {
			t.Fatalf("tie winner %x, want the smaller hash %x", winner.Hash, wantTie.Hash)
		}
	}

	// A candidate at the wrong height is refused, not resolved.
	if _, err := c.Resolve(1, []*Block{blockA, buildBlock(t, c, 2, 12*time.Second, "wrong-height", 1.0)}); err == nil {
		t.Errorf("candidate at another height accepted")
	}
}

// TestFinalBlockCannotBeDisplaced checks rule 1 of the finality rule: a
// committed block that is already final wins over a challenger carrying
// more approvals.
func TestFinalBlockCannotBeDisplaced(t *testing.T) {
	c := newTestChain(t)
	for h := int64(1); h <= 7; h++ {
		b := buildBlock(t, c, h, time.Duration(h)*6*time.Second, txSeed(h), 1.0)
		if err := c.Append(b); err != nil {
			t.Fatalf("append height %d: %v", h, err)
		}
	}
	// Tip 7 finalizes heights up to 1.
	if !c.IsFinal(1) {
		t.Fatal("height 1 should be final at tip 7")
	}
	committed, _ := c.Get(1)

	keys := make([]*signing.KeyPair, 3)
	for i := range keys {
		keys[i], _ = signing.GenerateKeyPair()
	}
	challenger := buildBlock(t, c, 1, 6*time.Second, "challenger", 9.0)
	challenger.Votes = []BlockVote{
		signVote(t, keys[0], challenger.Hash, "v1", VoteApprove),
		signVote(t, keys[1], challenger.Hash, "v2", VoteApprove),
		signVote(t, keys[2], challenger.Hash, "v3", VoteApprove),
	}

	winner, err := c.Resolve(1, []*Block{committed, challenger})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if winner.Hash != committed.Hash {
		t.Fatalf("final block displaced by a challenger with %d approvals", challenger.ApprovalCount())
	}
}

func TestCadence(t *testing.T) {
	c := newTestChain(t)
	if got := c.HeightAtTime(testGenesis); got != 0 {
		t.Errorf("HeightAtTime(genesis) = %d, want 0", got)
	}
	if got := c.HeightAtTime(testGenesis.Add(7 * time.Second)); got != 1 {
		t.Errorf("HeightAtTime(genesis+7s) = %d, want 1", got)
	}
	if got := c.HeightAtTime(testGenesis.Add(-time.Second)); got != 0 {
		t.Errorf("HeightAtTime before genesis = %d, want 0", got)
	}
	if got := c.ExpectedTime(3); !got.Equal(testGenesis.Add(18 * time.Second)) {
		t.Errorf("ExpectedTime(3) = %s, want genesis+18s", got)
	}
	for h := int64(0); h < 100; h++ {
		if got := c.HeightAtTime(c.ExpectedTime(h)); got != h {
			t.Fatalf("round trip at height %d gave %d", h, got)
		}
	}
}

func TestSelectValidators(t *testing.T) {
	cfg := DefaultConfig()
	nodes := []NodeStanding{
		{NodeID: "n-low", Reputation: 25.0, Online: true},      // below the floor
		{NodeID: "n-offline", Reputation: 95.0, Online: false}, // not online
		{NodeID: "n-b", Reputation: 85.0, Online: true},
		{NodeID: "n-a", Reputation: 90.0, Online: true},
		{NodeID: "n-c", Reputation: 35.0, Online: true},
	}
	got, err := SelectValidators(nodes, 3, cfg)
	if err != nil {
		t.Fatalf("SelectValidators: %v", err)
	}
	want := []string{"n-a", "n-b", "n-c"}
	if len(got) != len(want) {
		t.Fatalf("selection = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("selection = %v, want %v", got, want)
		}
	}

	// Ties in reputation fall to the node id, deterministically.
	tied := []NodeStanding{
		{NodeID: "z", Reputation: 50.0, Online: true},
		{NodeID: "a", Reputation: 50.0, Online: true},
		{NodeID: "m", Reputation: 50.0, Online: true},
	}
	first, _ := SelectValidators(tied, 3, cfg)
	second, _ := SelectValidators([]NodeStanding{tied[2], tied[0], tied[1]}, 3, cfg)
	if first[0] != "a" || first[1] != "m" || first[2] != "z" {
		t.Errorf("tie order = %v, want a,m,z", first)
	}
	if first[0] != second[0] {
		t.Errorf("selection depends on input order: %v vs %v", first, second)
	}

	// want clamps to MaxValidators.
	many := make([]NodeStanding, 0, 30)
	for i := 0; i < 30; i++ {
		many = append(many, NodeStanding{NodeID: strconv.Itoa(i), Reputation: 60.0, Online: true})
	}
	clamped, err := SelectValidators(many, 25, cfg)
	if err != nil {
		t.Fatalf("SelectValidators clamped: %v", err)
	}
	if len(clamped) != 21 {
		t.Errorf("clamped selection = %d, want 21", len(clamped))
	}

	// Fewer than the minimum eligible is an error.
	if _, err := SelectValidators(nodes[:3], 3, cfg); err == nil {
		t.Errorf("selection with 2 eligible validators accepted, want an error")
	}
}
