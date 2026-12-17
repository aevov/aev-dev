package p2p

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/signing"
)

// testMasterKey is the shared aevip encryption key for all test nodes.
var testMasterKey = []byte("aevqoin-p2p-test-master-key-0123")

// freeAddr reserves and returns a free 127.0.0.1 TCP address. The listener
// is closed immediately; a bind race would fail the node's Start loudly.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

// addrFromSeed derives a 20-byte AEV address from a seed string.
func addrFromSeed(t *testing.T, seed string) string {
	t.Helper()
	h := sha256.Sum256([]byte(seed))
	addr := "AEV" + hex.EncodeToString(h[:])[:40]
	if err := chain.ValidateProducerAddress(addr); err != nil {
		t.Fatalf("derived address invalid: %v", err)
	}
	return addr
}

// waitFor polls cond until it holds or the deadline passes.
func waitFor(t *testing.T, timeout time.Duration, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for %s", timeout, what)
}

func rejectedCount(t *testing.T, n *Node) uint64 {
	t.Helper()
	_, rejected := n.Counters()
	return rejected
}

func newTestNode(t *testing.T, nodeID, listenTCP string, peers []string, genesis time.Time) *Node {
	t.Helper()
	n, err := NewNode(Config{
		NodeID:          nodeID,
		ListenTCP:       listenTCP,
		Peers:           peers,
		MasterKey:       testMasterKey,
		GenesisTime:     genesis,
		ProducerAddress: addrFromSeed(t, nodeID+"-producer"),
	})
	if err != nil {
		t.Fatalf("new node %s: %v", nodeID, err)
	}
	return n
}

func signedTestTx(t *testing.T, key *signing.KeyPair, nonce uint64) Tx {
	t.Helper()
	tx := Tx{
		From:   addrFromSeed(t, "sender"),
		To:     addrFromSeed(t, "receiver"),
		Amount: 1_000_000,
		Fee:    1_000,
		Nonce:  nonce,
		Memo:   "p2p test",
	}
	if err := SignTx(key, &tx); err != nil {
		t.Fatalf("sign tx: %v", err)
	}
	return tx
}

func TestNewNodeValidatesConfig(t *testing.T) {
	base := func() Config {
		return Config{
			ListenTCP:       "127.0.0.1:0",
			MasterKey:       testMasterKey,
			ProducerAddress: addrFromSeed(t, "producer"),
		}
	}

	cfg := base()
	cfg.MasterKey = testMasterKey[:16]
	if _, err := NewNode(cfg); err == nil {
		t.Fatalf("expected refusal of a short master key")
	}

	cfg = base()
	cfg.ListenTCP = ""
	if _, err := NewNode(cfg); err == nil {
		t.Fatalf("expected refusal of an empty listen address")
	}

	cfg = base()
	cfg.ProducerAddress = "AEVnothex"
	if _, err := NewNode(cfg); err == nil {
		t.Fatalf("expected refusal of an invalid producer address")
	}
}

func TestTxSignVerifyAndTamperEvident(t *testing.T) {
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	tx := signedTestTx(t, key, 1)
	if err := VerifyTx(tx); err != nil {
		t.Fatalf("signed tx failed verification: %v", err)
	}

	tampered := tx
	tampered.Amount++
	if err := VerifyTx(tampered); err == nil {
		t.Fatalf("amount tamper was not detected")
	}

	forged := tx
	forged.Signature = hex.EncodeToString(make([]byte, 64))
	if err := VerifyTx(forged); err == nil {
		t.Fatalf("zero signature was not detected")
	}

	wrongKey, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tx2 := tx
	if err := SignTx(wrongKey, &tx2); err != nil {
		t.Fatalf("sign: %v", err)
	}
	tx2.Signature = tx.Signature
	if err := VerifyTx(tx2); err == nil {
		t.Fatalf("signature from a different key was not detected")
	}

	unsigned := tx
	unsigned.Signature = ""
	if err := VerifyTx(unsigned); err == nil {
		t.Fatalf("missing signature was not detected")
	}
}

func TestSubmitTxAcceptsValidAndRefusesBad(t *testing.T) {
	n := newTestNode(t, "solo", freeAddr(t), nil, time.Now().Add(-time.Hour))
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	tx := signedTestTx(t, key, 1)
	if err := n.SubmitTx(tx); err != nil {
		t.Fatalf("valid tx refused: %v", err)
	}
	if n.MempoolCount() != 1 {
		t.Fatalf("mempool count %d, want 1", n.MempoolCount())
	}

	if err := n.SubmitTx(tx); err == nil {
		t.Fatalf("duplicate tx was accepted")
	}

	bad := tx
	bad.Amount = 999
	if err := n.SubmitTx(bad); err == nil {
		t.Fatalf("tampered tx was accepted")
	}
	if n.MempoolCount() != 1 {
		t.Fatalf("mempool count after refusals %d, want 1", n.MempoolCount())
	}
}

// TestTwoNodesConverge is the unit 5 acceptance test: two nodes on separate
// ports, encrypted, one dialed to the other. A transaction submitted on node
// A reaches node B's mempool; a block produced on A appends on B; both chain
// tips carry the same hash.
func TestTwoNodesConverge(t *testing.T) {
	addrA := freeAddr(t)
	addrB := freeAddr(t)

	// Both nodes must share one genesis time: the genesis hash commits to
	// it, and a block whose parent hash was built over a different genesis
	// is refused by Chain.Append.
	genesis := time.Now().Add(-time.Hour)
	nodeA := newTestNode(t, "A", addrA, nil, genesis)
	nodeB := newTestNode(t, "B", addrB, []string{addrA}, genesis)

	if err := nodeA.Start(); err != nil {
		t.Fatalf("start A: %v", err)
	}
	defer nodeA.Stop()
	if err := nodeB.Start(); err != nil {
		t.Fatalf("start B: %v", err)
	}
	defer nodeB.Stop()

	waitFor(t, 10*time.Second, func() bool {
		return nodeA.SessionCount() >= 1 && nodeB.SessionCount() >= 1
	}, "the two nodes to hold one connected session each")

	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tx := signedTestTx(t, key, 1)

	if err := nodeA.SubmitTx(tx); err != nil {
		t.Fatalf("A submit: %v", err)
	}
	waitFor(t, 10*time.Second, func() bool {
		return nodeB.MempoolCount() >= 1
	}, "node B to receive the transaction in its mempool")

	block, err := nodeA.ProduceBlock(50.0, nil)
	if err != nil {
		t.Fatalf("A produce: %v", err)
	}
	if block.Height != 1 {
		t.Fatalf("block height %d, want 1", block.Height)
	}
	if len(block.TxHashes) != 1 || block.TxHashes[0] != TxHash(tx) {
		t.Fatalf("block does not carry the submitted transaction hash")
	}

	waitFor(t, 10*time.Second, func() bool {
		return nodeB.TipHeight() == 1
	}, "node B to append the block")

	bTip := nodeB.Chain().Tip()
	if bTip.Hash != block.Hash {
		t.Fatalf("tip hashes differ: B %x vs A %x", bTip.Hash, block.Hash)
	}
	if bTip.ParentHash != block.ParentHash {
		t.Fatalf("parent hashes differ")
	}
	if len(bTip.TxHashes) != 1 || bTip.TxHashes[0] != TxHash(tx) {
		t.Fatalf("B's block lost the transaction hash in transit")
	}
	if nodeB.MempoolCount() != 0 {
		t.Fatalf("B mempool still holds %d transactions after the block", nodeB.MempoolCount())
	}
}

// TestHelloTriggersBlockSync covers discovery: node A produces three blocks
// before B connects; B's hello reveals A's tip and A answers with the block
// run, so B converges without ever seeing the producing calls.
func TestHelloTriggersBlockSync(t *testing.T) {
	addrA := freeAddr(t)
	addrB := freeAddr(t)

	genesis := time.Now().Add(-time.Hour)
	nodeA := newTestNode(t, "A", addrA, nil, genesis)
	for i := 0; i < 3; i++ {
		if _, err := nodeA.ProduceBlock(40.0, nil); err != nil {
			t.Fatalf("A produce %d: %v", i, err)
		}
	}
	if err := nodeA.Start(); err != nil {
		t.Fatalf("start A: %v", err)
	}
	defer nodeA.Stop()

	nodeB := newTestNode(t, "B", addrB, []string{addrA}, genesis)
	if err := nodeB.Start(); err != nil {
		t.Fatalf("start B: %v", err)
	}
	defer nodeB.Stop()

	waitFor(t, 10*time.Second, func() bool {
		return nodeB.TipHeight() == 3
	}, "node B to sync three blocks from node A")

	for h := int64(1); h <= 3; h++ {
		aBlock, _ := nodeA.Chain().Get(h)
		bBlock, ok := nodeB.Chain().Get(h)
		if !ok {
			t.Fatalf("B missing block %d", h)
		}
		if aBlock.Hash != bBlock.Hash {
			t.Fatalf("block %d hash differs: A %x vs B %x", h, aBlock.Hash, bBlock.Hash)
		}
	}
}

// TestRelayedTxVerification grades the verification on the inbound relay
// path: a well-formed transaction from a peer enters the mempool, a
// tampered one is refused and counted as rejected.
func TestRelayedTxVerification(t *testing.T) {
	n := newTestNode(t, "R", freeAddr(t), nil, time.Now().Add(-time.Hour))
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tx := signedTestTx(t, key, 1)

	n.handleMessage(Message{Type: MsgTx, Tx: &tx}, nil)
	if n.MempoolCount() != 1 {
		t.Fatalf("relayed tx did not enter the mempool")
	}

	tampered := tx
	tampered.Amount++
	rejectedBefore := rejectedCount(t, n)
	n.handleMessage(Message{Type: MsgTx, Tx: &tampered}, nil)
	if n.MempoolCount() != 1 {
		t.Fatalf("tampered relayed tx entered the mempool")
	}
	if rejectedCount(t, n) != rejectedBefore+1 {
		t.Fatalf("rejection counter did not rise for the tampered tx")
	}
}

// TestTamperedBlockRefused feeds wire blocks directly into handleMessage.
// A block whose producer address was edited after signing-over-hash appends
// nowhere: Chain.Append recomputes the hash and refuses it.
func TestTamperedBlockRefused(t *testing.T) {
	n := newTestNode(t, "T", freeAddr(t), nil, time.Now().Add(-time.Hour))

	genesis := n.Chain().Tip()
	block, err := chain.NewBlock(1, genesis.Hash, time.Now().Add(time.Minute),
		nil, n.cfg.ProducerAddress, 25.0, nil)
	if err != nil {
		t.Fatalf("new block: %v", err)
	}

	raw, err := json.Marshal(block)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// The untampered block appends.
	n.handleMessage(Message{Type: MsgBlock, Block: raw}, nil)
	if n.TipHeight() != 1 {
		t.Fatalf("valid block did not append")
	}

	// Tampered: producer address edited, stated hash left as-is.
	var tampered chain.Block
	if err := json.Unmarshal(raw, &tampered); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	tampered.ProducerAddress = addrFromSeed(t, "attacker")
	rawTampered, err := json.Marshal(tampered)
	if err != nil {
		t.Fatalf("marshal tampered: %v", err)
	}

	rejectedBefore := rejectedCount(t, n)
	n.handleMessage(Message{Type: MsgBlock, Block: rawTampered}, nil)
	if n.TipHeight() != 1 {
		t.Fatalf("tampered block appended")
	}
	rejectedAfter := rejectedCount(t, n)
	if rejectedAfter != rejectedBefore+1 {
		t.Fatalf("rejection counter did not rise: %d -> %d", rejectedBefore, rejectedAfter)
	}

	// A duplicate of the valid block is refused by the height rule.
	n.handleMessage(Message{Type: MsgBlock, Block: raw}, nil)
	if n.TipHeight() != 1 {
		t.Fatalf("duplicate block appended over height %d", n.TipHeight())
	}
}
