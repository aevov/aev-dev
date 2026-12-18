package p2p

import (
	"fmt"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/signing"
)

// TestThreeValidatorNetworkReachesFinality is the unit 7 integration test.
// Three gossip nodes run over the real encrypted aevip transport in a full
// mesh (each dials the nodes above it, so every node holds two sessions and
// no pair is connected twice). They produce seven blocks round-robin — one
// per validator per height, cycling — gating each height on all three nodes
// having appended the previous one, so no fork can form. A signed
// transaction submitted before the run is included in the first block and
// removed from every mempool on inclusion.
//
// At height 7 the finality rule (FinalityDepth 6: a height is final once six
// blocks sit on top) makes height 1 final. The test grades, on all three
// nodes: the tip is 7 with one shared hash, every height 0..7 carries the
// same hash across nodes, height 1 and genesis are final, height 2 is not,
// and the mempool is empty.
func TestThreeValidatorNetworkReachesFinality(t *testing.T) {
	addrA := freeAddr(t)
	addrB := freeAddr(t)
	addrC := freeAddr(t)

	// One genesis for all three: the genesis hash commits to it, and a block
	// whose parent was built over a different genesis is refused by Append.
	genesis := time.Now().Add(-time.Hour)

	nodeA := newTestNode(t, "A", addrA, nil, genesis)
	nodeB := newTestNode(t, "B", addrB, []string{addrA}, genesis)
	nodeC := newTestNode(t, "C", addrC, []string{addrA, addrB}, genesis)
	nodes := []*Node{nodeA, nodeB, nodeC}

	for i, n := range nodes {
		if err := n.Start(); err != nil {
			t.Fatalf("start node %d: %v", i, err)
		}
		defer n.Stop()
	}

	// Full mesh: A holds inbound sessions from B and C, B holds an outbound
	// session to A and an inbound from C, C holds outbound sessions to A and
	// B. Every node therefore has two connected sessions.
	waitFor(t, 20*time.Second, func() bool {
		for _, n := range nodes {
			if n.SessionCount() < 2 {
				return false
			}
		}
		return true
	}, "all three nodes to hold two connected sessions")

	// Submit one transaction and let it reach every mempool before the first
	// block, so block 1 carries it and all three mempools drop it on inclusion.
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	tx := signedTestTx(t, key, 1)
	txHash := TxHash(tx)

	if err := nodeA.SubmitTx(tx); err != nil {
		t.Fatalf("submit tx: %v", err)
	}
	waitFor(t, 20*time.Second, func() bool {
		return nodeB.MempoolCount() >= 1 && nodeC.MempoolCount() >= 1
	}, "the transaction to reach nodes B and C")

	// Produce seven blocks round-robin, gating each height on convergence.
	const heights = 7
	for h := int64(1); h <= heights; h++ {
		producer := nodes[int(h-1)%len(nodes)]

		// Wait for the previous height to be present on every node before the
		// next producer builds on it, so the parent hash matches everywhere.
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
		if h == 1 && (len(block.TxHashes) != 1 || block.TxHashes[0] != txHash) {
			t.Fatalf("first block does not carry the submitted transaction: %+v", block.TxHashes)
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

	// Finality and convergence at the top of the run.
	for i, n := range nodes {
		ch := n.Chain()
		if ch.Tip().Height != heights {
			t.Fatalf("node %d tip height %d, want %d", i, ch.Tip().Height, heights)
		}
		if got := ch.FinalizedHeight(); got != heights-6 {
			t.Fatalf("node %d finalized height %d, want %d", i, got, heights-6)
		}
		if !ch.IsFinal(0) || !ch.IsFinal(1) {
			t.Fatalf("node %d does not treat genesis and height 1 as final", i)
		}
		if ch.IsFinal(2) {
			t.Fatalf("node %d treats height 2 as final before six blocks sit on it", i)
		}
		if n.MempoolCount() != 0 {
			t.Fatalf("node %d mempool still holds %d transactions after inclusion", i, n.MempoolCount())
		}

		// Every height 0..heights carries the same hash on every node.
		for h := int64(0); h <= heights; h++ {
			b, ok := ch.Get(h)
			if !ok {
				t.Fatalf("node %d missing height %d", i, h)
			}
			ref, _ := nodeA.Chain().Get(h)
			if b.Hash != ref.Hash {
				t.Fatalf("height %d hash differs: node %d %x vs node A %x", h, i, b.Hash, ref.Hash)
			}
			if h == 1 && (len(b.TxHashes) != 1 || b.TxHashes[0] != txHash) {
				t.Fatalf("node %d lost the transaction hash in block 1", i)
			}
		}
	}
}
