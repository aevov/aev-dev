package server

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// gateValidator is one registered validator: its id, the wallet address its
// blocks carry and the keystore directory holding its key.
type gateValidator struct {
	ID      string
	Address string
	Dir     string
}

// gateGenesis is one instant for every node in these tests. The genesis hash
// commits to it, so two nodes stamped apart build height-0 hashes no peer
// accepts.
var gateGenesis = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

// gateMasterKey is the shared gossip key. Every node here holds the same one,
// which is what makes the three read one network rather than three. The literal is
// 32 bytes: "gate-master-key-" plus sixteen hex characters, the width p2p.NewNode
// requires.
func gateMasterKey() []byte { return []byte("gate-master-key-0123456789abcdef") }

// gateAddr reserves a loopback port and releases it, so three nodes in one test
// never bind the same address.
func gateAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

// gateRegisterValidator registers one validator over app and gives it an active
// stake at the staking minimum, with its keystore under keystoreRoot. index names
// the stake id and the keystore directory, so one call writes one validator's
// three rows and one key file.
func gateRegisterValidator(t *testing.T, app *pocketbase.PocketBase, registry *validators.Registry, keystoreRoot string, index int) gateValidator {
	t.Helper()

	dir := filepath.Join(keystoreRoot, fmt.Sprintf("v%d", index))
	store, err := validatorstore.NewStore(dir)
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
	v, err := registry.Create(ctx, validators.Validator{
		ID:            id,
		PublicKey:     ks.PublicKey,
		WalletAddress: ks.Address,
		NodeID:        id,
	})
	if err != nil {
		t.Fatalf("register validator: %v", err)
	}
	if err := registry.EnsureNetworkNode(ctx, v, ""); err != nil {
		t.Fatalf("ensure network node: %v", err)
	}

	collection, err := app.Dao().FindCollectionByNameOrId(validators.StakesCollection)
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("stake_id", fmt.Sprintf("stake_gate_%d", index))
	record.Set("node_id", v.NodeID)
	record.Set("wallet_address", v.WalletAddress)
	record.Set("amount", registry.MinimumStake())
	record.Set("currency", "AQ")
	record.Set("started_at", time.Now())
	record.Set("locked_until", time.Now().AddDate(0, 0, 30))
	record.Set("slashed", false)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write stake: %v", err)
	}

	return gateValidator{ID: id, Address: v.WalletAddress, Dir: dir}
}

// gateFixture registers three validators over one database, each with a keystore
// and an active stake at the staking minimum. All three sit at the default
// reputation, so the producer schedule is the three wallet addresses ordered by
// validator id. The schedule is read back from the registry rather than assumed:
// the test grades against the order the selection rule produces, not against the
// order this fixture happened to register them in.
func gateFixture(t *testing.T) (*validators.Registry, []gateValidator, []string) {
	t.Helper()

	app := bootstrapRouteApp(t)
	registry := validators.NewRegistry(app)
	keystoreRoot := t.TempDir()

	specs := make([]gateValidator, 0, 3)
	for i := 0; i < 3; i++ {
		specs = append(specs, gateRegisterValidator(t, app, registry, keystoreRoot, i))
	}

	schedule, err := registry.ProducerSchedule(context.Background())
	if err != nil {
		t.Fatalf("producer schedule: %v", err)
	}
	if len(schedule) != len(specs) {
		t.Fatalf("schedule holds %d addresses, want %d", len(schedule), len(specs))
	}
	return registry, specs, schedule
}

// gateService builds one node over the shared registry with the producer address
// of the given validator and wraps it in a ChainService. listenTCP is the address
// the node binds when started and peers are the addresses it dials; a nil peer list
// leaves the node connected to nobody, which is what a test reading one node's own
// decision wants. The registry is attached before the node starts, so replay and
// production never interleave with a vote read.
func gateService(t *testing.T, nodeID string, registry *validators.Registry, spec gateValidator, listenTCP string, peers []string) *ChainService {
	t.Helper()

	node, err := p2p.NewNode(p2p.Config{
		NodeID:          nodeID,
		ListenTCP:       listenTCP,
		Peers:           peers,
		MasterKey:       gateMasterKey(),
		GenesisTime:     gateGenesis,
		ProducerAddress: spec.Address,
	})
	if err != nil {
		t.Fatalf("new node %s: %v", nodeID, err)
	}

	store, err := validatorstore.NewStore(spec.Dir)
	if err != nil {
		t.Fatalf("keystore store for %s: %v", nodeID, err)
	}

	svc := NewChainServiceFromNode(node)
	if err := svc.UseVoting(&p2p.Voting{Registry: registry, Keys: store}); err != nil {
		t.Fatalf("attach voting to %s: %v", nodeID, err)
	}
	return svc
}

// specFor returns the registered validator that holds the given wallet address.
func specFor(t *testing.T, specs []gateValidator, address string) gateValidator {
	t.Helper()
	for _, s := range specs {
		if s.Address == address {
			return s
		}
	}
	t.Fatalf("no registered validator holds %s", address)
	return gateValidator{}
}

// serviceIndexFor returns the position of the registered validator that holds the
// given wallet address. The schedule is ordered by reputation and validator id,
// which is not the order the fixture registered them in, so the node that must
// produce a height is found by address and not by index arithmetic.
func serviceIndexFor(t *testing.T, specs []gateValidator, address string) int {
	t.Helper()
	for i, s := range specs {
		if s.Address == address {
			return i
		}
	}
	t.Fatalf("no registered validator holds %s", address)
	return -1
}

// scheduledAddress returns the wallet address the schedule names for a height.
// Height 1 reads index 0 because height 0 is genesis, which NewChain builds and no
// producer appends. The test reads the same index the node reads.
func scheduledAddress(schedule []string, height int64) string {
	return schedule[int(height-1)%len(schedule)]
}

// waitForGate polls until cond holds or the timeout expires. It is the read that
// lets one node's append reach the others before the next height is produced.
func waitForGate(t *testing.T, timeout time.Duration, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out after %s waiting for %s", timeout, what)
}

// TestProduceOneAppendsOnlyForTheSelectedProducer grades the gate at the height
// the schedule names. Three nodes share one registry, hold the three eligible
// wallet addresses and are connected in a full mesh, so a block one node appends
// reaches the other two. For each of heights 1..3 the node the schedule names
// appends a block at that height whose producer address is the scheduled one,
// while the other two return no block and no error and keep their own tip where
// it was: a declined tick appends nothing, so it cannot put a second block at a
// height.
//
// After the run every node holds the same three blocks with the same hashes, each
// height's producer address is the scheduled one, and the three heights carry
// three different addresses — the three validators, one block each.
func TestProduceOneAppendsOnlyForTheSelectedProducer(t *testing.T) {
	registry, specs, schedule := gateFixture(t)

	// Full mesh: node 0 names no peers and holds two inbound sessions, node 1
	// dials node 0, node 2 dials nodes 0 and 1. Every node holds two connected
	// sessions, which is what lets one produceOne call reach the whole set.
	addrs := []string{gateAddr(t), gateAddr(t), gateAddr(t)}
	peers := [][]string{nil, {addrs[0]}, {addrs[0], addrs[1]}}

	services := make([]*ChainService, 0, len(specs))
	for i, spec := range specs {
		svc := gateService(t, fmt.Sprintf("gate-node-%d", i), registry, spec, addrs[i], peers[i])
		if err := svc.Node().Start(); err != nil {
			t.Fatalf("start gate node %d: %v", i, err)
		}
		defer svc.Node().Stop()
		services = append(services, svc)
	}

	waitForGate(t, 20*time.Second, func() bool {
		for _, svc := range services {
			if svc.Node().SessionCount() < 2 {
				return false
			}
		}
		return true
	}, "every node to hold two connected sessions")

	const heights = 3
	producers := make([]string, 0, heights)
	for h := int64(1); h <= heights; h++ {
		want := scheduledAddress(schedule, h)

		waitForGate(t, 20*time.Second, func() bool {
			for _, svc := range services {
				if svc.Node().TipHeight() != h-1 {
					return false
				}
			}
			return true
		}, fmt.Sprintf("every node to reach height %d before height %d", h-1, h))

		selected := serviceIndexFor(t, specs, want)
		for i, svc := range services {
			if i == selected {
				continue
			}
			block, err := svc.produceOne()
			if err != nil {
				t.Fatalf("node %d produceOne at height %d: %v", i, h, err)
			}
			if block != nil {
				t.Fatalf("node %d is not selected for height %d but produced a block", i, h)
			}
			if got := svc.Node().TipHeight(); got != h-1 {
				t.Fatalf("node %d tip is %d after a declined height %d, want %d", i, got, h, h-1)
			}
		}

		block, err := services[selected].produceOne()
		if err != nil {
			t.Fatalf("node %d produceOne at height %d: %v", selected, h, err)
		}
		if block == nil {
			t.Fatalf("height %d names %s, held by node %d, but nothing was produced", h, want, selected)
		}
		if block.Height != h {
			t.Fatalf("produced a block at height %d, want %d", block.Height, h)
		}
		if block.ProducerAddress != want {
			t.Fatalf("height %d block carries producer %s, want the scheduled %s", h, block.ProducerAddress, want)
		}
		producers = append(producers, block.ProducerAddress)
	}

	// The last block travels after the produceOne call that broadcast it, so the
	// convergence reads wait for it to reach every node rather than assume the
	// relay finished inside the call.
	waitForGate(t, 20*time.Second, func() bool {
		for _, svc := range services {
			if svc.Node().TipHeight() != heights {
				return false
			}
		}
		return true
	}, fmt.Sprintf("every node to reach height %d", heights))

	// Every node converged on the same three heights, and the three heights carry
	// three different producers: one block per height, one validator per block.
	for i, svc := range services {
		if got := svc.Node().TipHeight(); got != heights {
			t.Fatalf("node %d tip is %d, want %d", i, got, heights)
		}
		for h := int64(0); h <= heights; h++ {
			mine, ok := svc.Node().BlockAtHeight(h)
			if !ok {
				t.Fatalf("node %d holds no block at height %d", i, h)
			}
			theirs, ok := services[0].Node().BlockAtHeight(h)
			if !ok {
				t.Fatalf("node 0 holds no block at height %d", h)
			}
			if mine.Hash != theirs.Hash {
				t.Fatalf("node %d and node 0 disagree on the hash at height %d", i, h)
			}
			if h > 0 && mine.ProducerAddress != scheduledAddress(schedule, h) {
				t.Fatalf("node %d holds height %d produced by %s, want the scheduled %s",
					i, h, mine.ProducerAddress, scheduledAddress(schedule, h))
			}
		}
	}

	seen := make(map[string]bool, len(producers))
	for _, p := range producers {
		if seen[p] {
			t.Fatalf("two of heights 1..%d carry the producer %s", heights, p)
		}
		seen[p] = true
	}
	for _, want := range schedule {
		if !seen[want] {
			t.Fatalf("the schedule names %s but no height 1..%d carries it", want, heights)
		}
	}
}

// TestProduceOneDeclineLeavesTheQueueIntact grades what a declined tick costs.
// The node the schedule does not name at height 1 holds one submitted transaction
// and one queued ledger entry; after produceOne returns no block, both are still
// there, the ledger mark was never called and the tip is still 0. The paired read
// is the selected node at the same height: it produces, its block carries both
// hashes, its queue drains and its mark records height 1. A decline that took
// either queue fails the first read, and a produce that dropped the ledger entry
// fails the second.
func TestProduceOneDeclineLeavesTheQueueIntact(t *testing.T) {
	registry, specs, schedule := gateFixture(t)

	selected := gateService(t, "gate-selected", registry, specFor(t, specs, schedule[0]), gateAddr(t), nil)
	declined := gateService(t, "gate-declined", registry, specFor(t, specs, schedule[1]), gateAddr(t), nil)

	ledgerHash := sha256.Sum256([]byte("gate-ledger-entry"))

	declinedMarked := make(chan int64, 4)
	declined.Node().AddLedgerTx(ledgerHash, func(height int64) { declinedMarked <- height })
	if err := declined.Node().SubmitTx(gateTx(t, 1)); err != nil {
		t.Fatalf("submit tx to the declined node: %v", err)
	}

	selectedMarked := make(chan int64, 4)
	selected.Node().AddLedgerTx(ledgerHash, func(height int64) { selectedMarked <- height })
	if err := selected.Node().SubmitTx(gateTx(t, 2)); err != nil {
		t.Fatalf("submit tx to the selected node: %v", err)
	}

	block, err := declined.produceOne()
	if err != nil {
		t.Fatalf("declined node produceOne: %v", err)
	}
	if block != nil {
		t.Fatalf("the node the schedule does not name at height 1 produced a block")
	}
	if got := declined.Node().TipHeight(); got != 0 {
		t.Fatalf("declined node tip is %d after a declined height 1, want 0", got)
	}
	if got := declined.Node().MempoolCount(); got != 1 {
		t.Fatalf("declined node mempool holds %d transactions after a declined tick, want 1", got)
	}
	if got := declined.Node().PendingLedgerTxs(); got != 1 {
		t.Fatalf("declined node ledger queue holds %d entries after a declined tick, want 1", got)
	}
	select {
	case h := <-declinedMarked:
		t.Fatalf("declined node marked a ledger entry at height %d without producing", h)
	default:
	}

	block, err = selected.produceOne()
	if err != nil {
		t.Fatalf("selected node produceOne: %v", err)
	}
	if block == nil {
		t.Fatalf("height 1 names %s, held by the selected node, but nothing was produced", schedule[0])
	}
	if block.ProducerAddress != schedule[0] {
		t.Fatalf("height 1 block carries producer %s, want %s", block.ProducerAddress, schedule[0])
	}
	carries := false
	for _, h := range block.TxHashes {
		if h == ledgerHash {
			carries = true
		}
	}
	if !carries {
		t.Fatalf("the produced block does not carry the queued ledger entry: %d hashes", len(block.TxHashes))
	}
	if got := selected.Node().PendingLedgerTxs(); got != 0 {
		t.Fatalf("selected node ledger queue still holds %d entries after the block", got)
	}
	select {
	case h := <-selectedMarked:
		if h != 1 {
			t.Fatalf("ledger entry marked at height %d, want 1", h)
		}
	default:
		t.Fatalf("the produced block never marked the ledger entry")
	}
}

// gateTx builds one signed transaction over valid addresses, for a mempool read.
func gateTx(t *testing.T, nonce uint64) p2p.Tx {
	t.Helper()
	key, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("sender keygen: %v", err)
	}
	to, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("receiver keygen: %v", err)
	}
	tx := p2p.Tx{
		From:   key.Address,
		To:     to.Address,
		Amount: 1_000_000,
		Fee:    1_000,
		Nonce:  nonce,
		Memo:   "producer gate test",
	}
	pair, err := key.KeyPair()
	if err != nil {
		t.Fatalf("load the sender key: %v", err)
	}
	if err := p2p.SignTx(pair, &tx); err != nil {
		t.Fatalf("sign tx: %v", err)
	}
	return tx
}

// TestProducerLoopDeclinesAtEveryTickForANodeThatIsNotSelected grades the wiring:
// two running services, one holding the address the schedule names for height 1
// and one holding a different address. The selected service's loop appends height
// 1 within two chain intervals. The other service names no peers, so it cannot
// receive that block and its own tip stays at 0 — it declines at every tick,
// because the height it reads from its own tip is height 1 at each of them and the
// schedule names another node's address there. Without the gate the second service
// appends its own height-1 block on its first tick and the two chains diverge.
func TestProducerLoopDeclinesAtEveryTickForANodeThatIsNotSelected(t *testing.T) {
	registry, specs, schedule := gateFixture(t)

	selected := gateService(t, "loop-selected", registry, specFor(t, specs, schedule[0]), gateAddr(t), nil)
	declined := gateService(t, "loop-declined", registry, specFor(t, specs, schedule[1]), gateAddr(t), nil)

	if err := selected.Start(); err != nil {
		t.Fatalf("start the selected service: %v", err)
	}
	defer selected.Stop()
	if err := declined.Start(); err != nil {
		t.Fatalf("start the declined service: %v", err)
	}
	defer declined.Stop()

	waitForGate(t, 30*time.Second, func() bool {
		return selected.Node().TipHeight() >= 1
	}, "the selected node's loop to append height 1")

	block, ok := selected.Node().BlockAtHeight(1)
	if !ok {
		t.Fatalf("the selected node holds no block at height 1")
	}
	if block.ProducerAddress != schedule[0] {
		t.Fatalf("height 1 carries producer %s, want the scheduled %s", block.ProducerAddress, schedule[0])
	}
	if got := declined.Node().TipHeight(); got != 0 {
		t.Fatalf("the node the schedule does not name at height 1 appended height %d of its own", got)
	}
	if got := declined.Node().MempoolCount(); got != 0 {
		t.Fatalf("the declined node holds %d transactions in its mempool", got)
	}
}
