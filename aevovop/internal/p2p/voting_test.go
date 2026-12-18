package p2p

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/chainstore"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// votingValidator is one registered validator a test node votes with: the id,
// the keystore holding its BIP-340 key, and the wallet address its blocks are
// produced under.
type votingValidator struct {
	ID       string
	Address  string
	KeyStore *walletstore.KeyStore
	Dir      string
}

// bootstrapVotingApp creates a PocketBase app on a temporary data directory,
// runs Bootstrap and applies every registered migration, so validator_keys,
// stakes, chain_blocks and neurosymbolic_nodes exist as the running node leaves
// them. The registry and the block store read this one app, which is the shape
// the deployment has: one database holding both the validator set and the chain.
func bootstrapVotingApp(t *testing.T) *pocketbase.PocketBase {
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

// registerVotingValidator registers one validator: a generated BIP-340 key
// saved to a keystore directory, the validator row, its paired network registry
// row at the default reputation and online status, and one active stake at the
// staking minimum. Those four are what the eligibility rule reads, so a
// validator registered here is eligible.
func registerVotingValidator(t *testing.T, app *pocketbase.PocketBase, reg *validators.Registry, keystoreDir string) votingValidator {
	t.Helper()

	store, err := validatorstore.NewStore(keystoreDir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := validatorstore.ValidatorID(ks.PublicKey)
	if err := store.Save(id, ks); err != nil {
		t.Fatalf("save keystore: %v", err)
	}

	ctx := context.Background()
	v, err := reg.Create(ctx, validators.Validator{
		ID:            id,
		PublicKey:     ks.PublicKey,
		WalletAddress: ks.Address,
		NodeID:        id,
	})
	if err != nil {
		t.Fatalf("register validator: %v", err)
	}
	if err := reg.EnsureNetworkNode(ctx, v, ""); err != nil {
		t.Fatalf("ensure network node: %v", err)
	}

	collection, err := app.Dao().FindCollectionByNameOrId(validators.StakesCollection)
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("stake_id", "stake_test_"+id)
	record.Set("node_id", v.NodeID)
	record.Set("wallet_address", v.WalletAddress)
	record.Set("amount", reg.MinimumStake())
	record.Set("currency", "AEV")
	record.Set("started_at", time.Now())
	record.Set("locked_until", time.Now().AddDate(0, 0, 30))
	record.Set("slashed", false)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write stake: %v", err)
	}

	return votingValidator{ID: id, Address: v.WalletAddress, KeyStore: ks, Dir: keystoreDir}
}

// unstakeValidator removes the validator's active stake, which takes it out of
// the eligible set: with no eligible validator the producer rule stops applying.
func unstakeValidator(t *testing.T, app *pocketbase.PocketBase, wallet string) {
	t.Helper()
	records, err := app.Dao().FindRecordsByFilter(validators.StakesCollection,
		"wallet_address = {:w}", "-created", 0, 0, map[string]interface{}{"w": wallet})
	if err != nil {
		t.Fatalf("read stakes: %v", err)
	}
	for _, rec := range records {
		rec.Set("unstaked_at", time.Now())
		if err := app.Dao().SaveRecord(rec); err != nil {
			t.Fatalf("rewrite stake: %v", err)
		}
	}
}

// newVotingNode builds a node whose blocks are produced under a given producer
// address, which is what the registry's producer rule reads.
func newVotingNode(t *testing.T, nodeID, listenTCP string, peers []string, genesis time.Time, producerAddress string) *Node {
	t.Helper()
	n, err := NewNode(Config{
		NodeID:          nodeID,
		ListenTCP:       listenTCP,
		Peers:           peers,
		MasterKey:       testMasterKey,
		GenesisTime:     genesis,
		ProducerAddress: producerAddress,
	})
	if err != nil {
		t.Fatalf("new node %s: %v", nodeID, err)
	}
	return n
}

// signWith signs one decision over a block hash with one validator's key.
func signWith(t *testing.T, ks *walletstore.KeyStore, hash [32]byte, validatorID, decision string) chain.BlockVote {
	t.Helper()
	pair, err := ks.KeyPair()
	if err != nil {
		t.Fatalf("load the voting key: %v", err)
	}
	vote, err := chain.SignBlockVote(pair, hash, validatorID, decision)
	if err != nil {
		t.Fatalf("SignBlockVote: %v", err)
	}
	return vote
}

// TestThreeNodeVotingNetworkReachesThreeApprovals is the extended integration
// test for the vote runtime. Three nodes gossip over the real encrypted aevip
// transport in a full mesh, each holding one registered validator key and
// producing blocks under that validator's wallet address. They produce seven
// blocks round-robin, gating each height on all three nodes having appended the
// previous one.
//
// The reads it grades, on all three nodes: heights 1..7 each carry three
// approvals from three different validator ids, every vote verifies over its own
// block hash, the eligible set is three with a quorum of three, and a chain
// replayed from the store node A wrote through the same database comes back with
// the same votes at the same heights. That last read is the restart: node A
// persists every block it appends and every vote that attaches to it, write
// ahead, so a converged in-memory chain implies the rows hold the same votes.
func TestThreeNodeVotingNetworkReachesThreeApprovals(t *testing.T) {
	app := bootstrapVotingApp(t)
	registry := validators.NewRegistry(app)
	blockStore := chainstore.NewPocketBaseStore(app)

	keystoreRoot := t.TempDir()
	specs := make([]votingValidator, 0, 3)
	for i := 0; i < 3; i++ {
		dir := filepath.Join(keystoreRoot, fmt.Sprintf("v%d", i))
		specs = append(specs, registerVotingValidator(t, app, registry, dir))
	}

	eligible, err := registry.Eligible(context.Background())
	if err != nil {
		t.Fatalf("Eligible: %v", err)
	}
	if len(eligible) != 3 {
		t.Fatalf("eligible validators = %d, want 3", len(eligible))
	}
	quorum, err := registry.Quorum(context.Background())
	if err != nil || quorum != 3 {
		t.Fatalf("Quorum = %d, %v; want 3, nil", quorum, err)
	}

	addrA := freeAddr(t)
	addrB := freeAddr(t)
	addrC := freeAddr(t)
	listen := []string{addrA, addrB, addrC}
	genesis := time.Now().Add(-time.Hour)

	nodes := make([]*Node, 0, 3)
	for i, spec := range specs {
		var peers []string
		if i > 0 {
			peers = listen[:i]
		}
		n := newVotingNode(t, fmt.Sprintf("V%d", i), listen[i], peers, genesis, spec.Address)
		keys, err := validatorstore.NewStore(spec.Dir)
		if err != nil {
			t.Fatalf("keystore store for node %d: %v", i, err)
		}
		if err := n.UseVoting(&Voting{Registry: registry, Keys: keys}); err != nil {
			t.Fatalf("use voting on node %d: %v", i, err)
		}
		if !n.VotingEnabled() {
			t.Fatalf("node %d reports voting disabled", i)
		}
		if i == 0 {
			// Node A is the one whose rows the restart read below uses. It must be
			// attached before Start, like every chain-store attachment.
			if err := n.UseChainStore(blockStore); err != nil {
				t.Fatalf("use chain store on node A: %v", err)
			}
		}
		if err := n.Start(); err != nil {
			t.Fatalf("start node %d: %v", i, err)
		}
		defer n.Stop()
		nodes = append(nodes, n)
	}

	waitFor(t, 20*time.Second, func() bool {
		for _, n := range nodes {
			if n.SessionCount() < 2 {
				return false
			}
		}
		return true
	}, "all three nodes to hold two connected sessions")

	const heights = 7
	for h := int64(1); h <= heights; h++ {
		producer := nodes[int(h-1)%len(nodes)]

		waitFor(t, 20*time.Second, func() bool {
			for _, n := range nodes {
				if n.TipHeight() != h-1 {
					return false
				}
			}
			return true
		}, fmt.Sprintf("all nodes to reach height %d before height %d", h-1, h))

		block, err := producer.ProduceBlock(50.0, nil)
		if err != nil {
			t.Fatalf("node producing height %d: %v", h, err)
		}
		if block.Height != h {
			t.Fatalf("produced block at height %d, want %d", block.Height, h)
		}

		waitFor(t, 20*time.Second, func() bool {
			for _, n := range nodes {
				if n.TipHeight() != h {
					return false
				}
			}
			return true
		}, fmt.Sprintf("all nodes to append height %d", h))
	}

	// Votes travel on their own messages, so the third approval lands after the
	// block does. Wait for it on every node at every height.
	waitFor(t, 30*time.Second, func() bool {
		for _, n := range nodes {
			for h := int64(1); h <= heights; h++ {
				b, ok := n.BlockAtHeight(h)
				if !ok {
					return false
				}
				if b.ApprovalCount() != 3 {
					return false
				}
				if err := b.VerifyAllVotes(); err != nil {
					return false
				}
			}
		}
		return true
	}, "three verified approvals at heights 1..7 on all three nodes")

	for i, n := range nodes {
		tip, finalized := n.TipAndFinalized()
		if tip != heights {
			t.Fatalf("node %d tip height %d, want %d", i, tip, heights)
		}
		if finalized != heights-6 {
			t.Fatalf("node %d finalized height %d, want %d: finality stays depth-based", i, finalized, heights-6)
		}
		for h := int64(1); h <= heights; h++ {
			b, ok := n.BlockAtHeight(h)
			if !ok {
				t.Fatalf("node %d missing height %d", i, h)
			}
			if got := b.ApprovalCount(); got != 3 {
				t.Fatalf("node %d height %d carries %d approvals, want 3", i, h, got)
			}
			seen := make(map[string]bool, 3)
			for _, vote := range b.Votes {
				if vote.Decision != chain.VoteApprove {
					t.Fatalf("node %d height %d carries a %q decision, want %q", i, h, vote.Decision, chain.VoteApprove)
				}
				if seen[vote.ValidatorID] {
					t.Fatalf("node %d height %d carries two votes from %s", i, h, vote.ValidatorID)
				}
				seen[vote.ValidatorID] = true
				if err := chain.VerifyVote(b.Hash, vote); err != nil {
					t.Fatalf("node %d height %d carries a vote that does not verify: %v", i, h, err)
				}
			}
			if len(seen) != 3 {
				t.Fatalf("node %d height %d carries votes from %d validators, want 3", i, h, len(seen))
			}
			if got := b.ApprovalCount(); got < quorum {
				t.Fatalf("node %d height %d reaches %d approvals, below the quorum %d", i, h, got, quorum)
			}
		}
		if got := n.VotesFailed(); got != 0 {
			t.Fatalf("node %d failed to attach %d votes", i, got)
		}
		if n.PendingVotes() != 0 {
			t.Fatalf("node %d still holds %d votes after the run", i, n.PendingVotes())
		}
	}

	// The restart read: a chain replayed from the database node A wrote through
	// comes back with the same tip and the same votes at every height.
	restarted, err := chain.NewChain(genesis)
	if err != nil {
		t.Fatalf("NewChain for the restart read: %v", err)
	}
	if err := restarted.UseStore(blockStore); err != nil {
		t.Fatalf("restart UseStore: %v", err)
	}
	if restarted.Tip().Height != heights {
		t.Fatalf("replayed tip height %d, want %d", restarted.Tip().Height, heights)
	}
	for h := int64(1); h <= heights; h++ {
		got, ok := restarted.Get(h)
		if !ok {
			t.Fatalf("the replayed chain has no height %d", h)
		}
		live, _ := nodes[0].BlockAtHeight(h)
		if got.Hash != live.Hash {
			t.Fatalf("height %d hash differs after the restart read: %x vs %x", h, got.Hash, live.Hash)
		}
		if len(got.Votes) != 3 {
			t.Fatalf("the replayed height %d carries %d votes, want 3", h, len(got.Votes))
		}
		if got := got.ApprovalCount(); got != 3 {
			t.Fatalf("the replayed height %d reports %d approvals, want 3", h, got)
		}
		if err := got.VerifyAllVotes(); err != nil {
			t.Fatalf("a replayed vote does not verify at height %d: %v", h, err)
		}
	}
}

// TestVoteGossipRefusesForeignAndUnknownBlockVotes grades the four refusals an
// inbound vote must meet and the one hold the node makes. One node holds the key
// of validator one; validator two is registered and eligible but its key is
// elsewhere.
//
// The rows: a vote from a key the registry does not know is refused; a vote over
// a block hash that is not on this chain is refused and held; a vote whose hash
// string does not decode is refused; and the held vote attaches when its block
// arrives, which is the read that proves the hold is not a drop.
func TestVoteGossipRefusesForeignAndUnknownBlockVotes(t *testing.T) {
	app := bootstrapVotingApp(t)
	registry := validators.NewRegistry(app)

	keystoreRoot := t.TempDir()
	first := registerVotingValidator(t, app, registry, filepath.Join(keystoreRoot, "v0"))
	second := registerVotingValidator(t, app, registry, filepath.Join(keystoreRoot, "v1"))

	node := newVotingNode(t, "S", freeAddr(t), nil, time.Now().Add(-time.Hour), first.Address)
	keys, err := validatorstore.NewStore(first.Dir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	if err := node.UseVoting(&Voting{Registry: registry, Keys: keys}); err != nil {
		t.Fatalf("use voting: %v", err)
	}
	if err := node.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer node.Stop()

	produced, err := node.ProduceBlock(50.0, nil)
	if err != nil {
		t.Fatalf("produce block: %v", err)
	}
	if got := produced.ApprovalCount(); got != 1 {
		t.Fatalf("the produced block carries %d approvals, want the producer's own 1", got)
	}

	// Build the next block over the tip without appending it: the vote for it
	// arrives before the block does.
	next, err := chain.NewBlock(produced.Height+1, produced.Hash, time.Now().Add(time.Minute),
		nil, first.Address, 40.0, nil)
	if err != nil {
		t.Fatalf("NewBlock: %v", err)
	}

	rejectedBefore := rejectedCount(t, node)
	foreign, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	foreignVote, err := chain.SignBlockVote(foreign, next.Hash,
		validatorstore.ValidatorID(hex.EncodeToString(foreign.Public)), chain.VoteApprove)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	node.handleMessage(Message{
		Type:      MsgVote,
		NodeID:    "F",
		BlockHash: EncodeBlockHash(next.Hash),
		Vote:      &foreignVote,
	}, nil)
	if got := rejectedCount(t, node); got != rejectedBefore+1 {
		t.Fatalf("a vote from an unregistered key did not raise the rejection counter: %d -> %d", rejectedBefore, got)
	}
	if got := produced.ApprovalCount(); got != 1 {
		t.Fatalf("an unregistered key's vote attached: %d approvals", got)
	}

	// A vote over a hash that is not on this chain: refused for now, held for the
	// block that may still arrive.
	held := signWith(t, second.KeyStore, next.Hash, second.ID, chain.VoteApprove)
	node.handleMessage(Message{
		Type:      MsgVote,
		NodeID:    "T",
		BlockHash: EncodeBlockHash(next.Hash),
		Vote:      &held,
	}, nil)
	if got := rejectedCount(t, node); got != rejectedBefore+2 {
		t.Fatalf("a vote for an unknown block did not raise the rejection counter: %d -> %d", rejectedBefore+1, got)
	}
	if node.PendingVotes() != 1 {
		t.Fatalf("the node holds %d votes for unknown blocks, want 1", node.PendingVotes())
	}
	if got := produced.ApprovalCount(); got != 1 {
		t.Fatalf("a held vote attached before its block: %d approvals", got)
	}

	// A hash string that does not decode.
	node.handleMessage(Message{
		Type:      MsgVote,
		NodeID:    "B",
		BlockHash: "not-a-hash",
		Vote:      &held,
	}, nil)
	if got := rejectedCount(t, node); got != rejectedBefore+3 {
		t.Fatalf("an undecodable block hash did not raise the rejection counter: %d -> %d", rejectedBefore+2, got)
	}

	// The block arrives: it appends, the node casts its own approval, and the
	// held vote attaches with it.
	raw, err := json.Marshal(next)
	if err != nil {
		t.Fatalf("marshal block: %v", err)
	}
	node.handleMessage(Message{Type: MsgBlock, Block: raw}, nil)
	if node.TipHeight() != 2 {
		t.Fatalf("tip height %d, want 2", node.TipHeight())
	}
	appended, _ := node.BlockAtHeight(2)
	if got := appended.ApprovalCount(); got != 2 {
		t.Fatalf("height 2 carries %d approvals, want 2: the producer's own and the held one", got)
	}
	if node.PendingVotes() != 0 {
		t.Fatalf("the node still holds %d votes after its block arrived", node.PendingVotes())
	}
	if err := appended.VerifyAllVotes(); err != nil {
		t.Fatalf("a vote on height 2 does not verify: %v", err)
	}
	seen := make(map[string]bool, 2)
	for _, vote := range appended.Votes {
		seen[vote.ValidatorID] = true
	}
	if !seen[first.ID] || !seen[second.ID] {
		t.Fatalf("height 2 carries votes from %v, want both validators", idsOf(seen))
	}
}

// TestProducerOutsideTheEligibleSetIsRefused grades the producer rule and the
// reject decision it produces. With one eligible validator, a valid block from
// another address is refused before it touches the chain and the node signs a
// reject decision over it. With no eligible validator the rule does not apply and
// the same block appends, which is the behavior a node with no registered
// validator set had before the vote runtime existed.
func TestProducerOutsideTheEligibleSetIsRefused(t *testing.T) {
	app := bootstrapVotingApp(t)
	registry := validators.NewRegistry(app)

	keystoreRoot := t.TempDir()
	own := registerVotingValidator(t, app, registry, filepath.Join(keystoreRoot, "v0"))

	node := newVotingNode(t, "P", freeAddr(t), nil, time.Now().Add(-time.Hour), own.Address)
	keys, err := validatorstore.NewStore(own.Dir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	if err := node.UseVoting(&Voting{Registry: registry, Keys: keys}); err != nil {
		t.Fatalf("use voting: %v", err)
	}
	if err := node.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer node.Stop()

	outsider := addrFromSeed(t, "outside-the-set")
	block, err := chain.NewBlock(1, node.TipBlock().Hash, time.Now().Add(time.Minute),
		nil, outsider, 40.0, nil)
	if err != nil {
		t.Fatalf("NewBlock: %v", err)
	}
	raw, err := json.Marshal(block)
	if err != nil {
		t.Fatalf("marshal block: %v", err)
	}

	rejectedBefore := rejectedCount(t, node)
	castBefore := node.VotesCast()
	node.handleMessage(Message{Type: MsgBlock, Block: raw}, nil)

	if node.TipHeight() != 0 {
		t.Fatalf("a block from an address outside the eligible set appended: tip %d", node.TipHeight())
	}
	if got := rejectedCount(t, node); got != rejectedBefore+1 {
		t.Fatalf("the refusal did not raise the rejection counter: %d -> %d", rejectedBefore, got)
	}
	if got := node.VotesCast(); got != castBefore+1 {
		t.Fatalf("the node cast %d votes, want 1 more than the %d it held: the reject decision", got, castBefore)
	}
	if got := node.VotesFailed(); got != 0 {
		t.Fatalf("the reject decision failed to broadcast: %d failures", got)
	}
	if node.PendingVotes() != 0 {
		t.Fatalf("the node holds %d votes after refusing the block", node.PendingVotes())
	}

	// With no eligible validator the producer rule does not apply.
	unstakeValidator(t, app, own.Address)
	eligible, err := registry.Eligible(context.Background())
	if err != nil {
		t.Fatalf("Eligible: %v", err)
	}
	if len(eligible) != 0 {
		t.Fatalf("eligible validators after unstaking = %d, want 0", len(eligible))
	}
	allowed, err := registry.ProducerAllowed(context.Background(), outsider)
	if err != nil || !allowed {
		t.Fatalf("ProducerAllowed with no eligible validator = %v, %v; want true, nil", allowed, err)
	}

	node.handleMessage(Message{Type: MsgBlock, Block: raw}, nil)
	if node.TipHeight() != 1 {
		t.Fatalf("tip height %d, want 1: the same block appends once the validator set is empty", node.TipHeight())
	}
	if got := node.TipBlock().ApprovalCount(); got != 0 {
		t.Fatalf("the appended block carries %d approvals, want 0: an ineligible validator casts nothing", got)
	}
}

func idsOf(seen map[string]bool) []string {
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out
}
