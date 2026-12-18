package p2p

import (
	"strings"
	"testing"
	"time"
)

// catchUpBlocks is the number of blocks the producing node builds before the
// joining node connects. It is above maxSyncBlocks (50) on purpose: one answer to
// MsgGetBlocks cannot carry the whole run, so a node that relies on the hello
// request alone stops at height 50 and never reaches the tip. Only the periodic
// re-sync walks it the rest of the way.
const catchUpBlocks = 60

// TestJoiningNodeReachesPeerTipPastMaxSyncBlocks grades catch-up by sync. Node A
// produces catchUpBlocks blocks and starts; node B starts at the same genesis time
// and connects to A. B must reach A's tip with the same hash at every height, and
// every block must carry A's producer address: B holds a different producer
// address and produces nothing, so a block carrying B's address would mean B
// re-produced the run rather than receiving it.
func TestJoiningNodeReachesPeerTipPastMaxSyncBlocks(t *testing.T) {
	addrA, addrB := freeAddr(t), freeAddr(t)
	genesis := time.Now().Add(-2 * time.Hour)

	nodeA := newTestNode(t, "A", addrA, nil, genesis)
	for i := 0; i < catchUpBlocks; i++ {
		if _, err := nodeA.ProduceBlock(40.0, nil); err != nil {
			t.Fatalf("A produce %d: %v", i, err)
		}
	}
	if got := nodeA.TipHeight(); got != catchUpBlocks {
		t.Fatalf("A tip is %d, want %d", got, catchUpBlocks)
	}

	// A listens before B dials: Start dials each configured peer once and does not
	// retry one that is down, so a B started first would connect to nothing.
	if err := nodeA.Start(); err != nil {
		t.Fatalf("start A: %v", err)
	}
	defer nodeA.Stop()

	nodeB := newTestNode(t, "B", addrB, []string{addrA}, genesis)
	if err := nodeB.Start(); err != nil {
		t.Fatalf("start B: %v", err)
	}
	defer nodeB.Stop()

	if nodeB.cfg.ProducerAddress == nodeA.cfg.ProducerAddress {
		t.Fatalf("the two nodes share a producer address %s; the read would not separate sync from re-production",
			nodeB.cfg.ProducerAddress)
	}

	waitFor(t, 30*time.Second, func() bool {
		return nodeB.TipHeight() == catchUpBlocks
	}, "node B to reach node A's tip by sync")

	for h := int64(0); h <= catchUpBlocks; h++ {
		aBlock, ok := nodeA.Chain().Get(h)
		if !ok {
			t.Fatalf("A missing block %d", h)
		}
		bBlock, ok := nodeB.Chain().Get(h)
		if !ok {
			t.Fatalf("B missing block %d", h)
		}
		if aBlock.Hash != bBlock.Hash {
			t.Fatalf("block %d hash differs: A %x vs B %x", h, aBlock.Hash, bBlock.Hash)
		}
		if h > 0 && bBlock.ProducerAddress != nodeA.cfg.ProducerAddress {
			// Genesis carries the zero producer address on both nodes, so the
			// address read applies to the produced heights, which is where a
			// re-produced run would name B instead of A.
			t.Fatalf("block %d on B carries producer %s, want the received %s",
				h, bBlock.ProducerAddress, nodeA.cfg.ProducerAddress)
		}
	}

	if conflict, ok := nodeB.LastBlockConflict(); ok {
		t.Fatalf("B reported a conflict while syncing the same chain: %v", conflict)
	}

	// A re-sync asks for a run of heights and overlaps what the joining node
	// already received from the hello request, so the overlapping heights arrive
	// twice. A duplicate of a block this node holds is not a failure: the read
	// below is what grades that, and it fails when the overlap is counted as a
	// rejection.
	if got := rejectedCount(t, nodeB); got != 0 {
		t.Fatalf("B counted %d rejections while syncing the same chain, want 0", got)
	}

	// The hello request carries at most maxSyncBlocks blocks, so B cannot have
	// arrived at the tip in one answer. The count below is the read that says the
	// re-sync ran: B passed height maxSyncBlocks, which no single answer carries.
	if nodeB.TipHeight() <= maxSyncBlocks {
		t.Fatalf("B tip %d does not exceed maxSyncBlocks %d; the run was not graded",
			nodeB.TipHeight(), maxSyncBlocks)
	}
}

// TestDifferentGenesisHashProducesANamedConflict grades the divergence report.
// Two nodes started with different genesis times hold different height-0 blocks.
// When one offers its height-0 block to the other, the receiving node must report
// a named conflict carrying the height and both hashes. A rising rejection counter
// would not name either hash, so the read is the conflict itself and the text of
// its error.
func TestDifferentGenesisHashProducesANamedConflict(t *testing.T) {
	addrA, addrB := freeAddr(t), freeAddr(t)
	genesisA := time.Now().Add(-time.Hour)
	genesisB := genesisA.Add(time.Second)

	nodeA := newTestNode(t, "A", addrA, nil, genesisA)
	if err := nodeA.Start(); err != nil {
		t.Fatalf("start A: %v", err)
	}
	defer nodeA.Stop()

	nodeB := newTestNode(t, "B", addrB, []string{addrA}, genesisB)
	if err := nodeB.Start(); err != nil {
		t.Fatalf("start B: %v", err)
	}
	defer nodeB.Stop()

	aGenesis, ok := nodeA.Chain().Get(0)
	if !ok {
		t.Fatal("A has no genesis block")
	}
	bGenesis, ok := nodeB.Chain().Get(0)
	if !ok {
		t.Fatal("B has no genesis block")
	}
	if aGenesis.Hash == bGenesis.Hash {
		t.Fatalf("the two nodes share a genesis hash %x; the fixture does not grade the conflict",
			aGenesis.Hash)
	}

	wantLocal := EncodeBlockHash(bGenesis.Hash)
	wantPeer := EncodeBlockHash(aGenesis.Hash)

	waitFor(t, 30*time.Second, func() bool {
		_, ok := nodeB.LastBlockConflict()
		return ok
	}, "node B to report the height-0 conflict with node A")

	conflict, ok := nodeB.LastBlockConflict()
	if !ok {
		t.Fatal("no conflict reported")
	}
	if conflict.Height != 0 {
		t.Fatalf("the conflict names height %d, want 0", conflict.Height)
	}
	if conflict.LocalHash != wantLocal {
		t.Fatalf("the conflict names local hash %s, want %s", conflict.LocalHash, wantLocal)
	}
	if conflict.PeerHash != wantPeer {
		t.Fatalf("the conflict names peer hash %s, want %s", conflict.PeerHash, wantPeer)
	}

	text := conflict.Error()
	if !strings.Contains(text, wantLocal) || !strings.Contains(text, wantPeer) {
		t.Fatalf("the conflict text carries neither hash: %q", text)
	}
	if !strings.Contains(text, "height 0") {
		t.Fatalf("the conflict text does not name the height: %q", text)
	}

	// B refuses the offered block rather than adopting it: its chain stays at
	// genesis, which is the difference between a named refusal and a silent move.
	if got := nodeB.TipHeight(); got != 0 {
		t.Fatalf("B tip is %d after refusing the peer's genesis, want 0", got)
	}
}
