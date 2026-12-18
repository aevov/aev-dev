package p2p

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
)

// newScheduleFixture builds three gossip nodes over one registry, each holding
// one registered validator key and producing blocks under that validator's wallet
// address. The nodes are not started: SelectedProducer reads the registry and
// its own configuration, so no listener and no session is needed, and a test
// that bound three ports would hold them for the whole run.
func newScheduleFixture(t *testing.T) (*validators.Registry, []*Node, []string) {
	t.Helper()

	app := bootstrapVotingApp(t)
	registry := validators.NewRegistry(app)

	keystoreRoot := t.TempDir()
	specs := make([]votingValidator, 0, 3)
	for i := 0; i < 3; i++ {
		dir := filepath.Join(keystoreRoot, fmt.Sprintf("v%d", i))
		specs = append(specs, registerVotingValidator(t, app, registry, dir))
	}

	// Three distinct addresses, so "exactly one node is selected" is a read about
	// the schedule and not about two nodes sharing a wallet.
	seen := make(map[string]bool, len(specs))
	for _, spec := range specs {
		if seen[spec.Address] {
			t.Fatalf("two validators share the wallet address %s", spec.Address)
		}
		seen[spec.Address] = true
	}

	schedule, err := registry.ProducerSchedule(context.Background())
	if err != nil {
		t.Fatalf("ProducerSchedule: %v", err)
	}
	if len(schedule) != 3 {
		t.Fatalf("schedule holds %d addresses, want 3: %v", len(schedule), schedule)
	}

	genesis := time.Now().Add(-time.Hour)
	nodes := make([]*Node, 0, 3)
	for i, spec := range specs {
		n := newVotingNode(t, fmt.Sprintf("V%d", i), freeAddr(t), nil, genesis, spec.Address)
		keys, err := validatorstore.NewStore(spec.Dir)
		if err != nil {
			t.Fatalf("keystore store for node %d: %v", i, err)
		}
		if err := n.UseVoting(&Voting{Registry: registry, Keys: keys}); err != nil {
			t.Fatalf("use voting on node %d: %v", i, err)
		}
		nodes = append(nodes, n)
	}

	return registry, nodes, schedule
}

// TestSelectedProducerNamesOneNodePerHeight grades the index rule a federation
// runs on: the block at height h is produced by the address at
// (h-1)%len(schedule), so exactly one of three nodes is selected at every
// height and all three name the same address, because they read one schedule.
// Over nine heights each node is selected three times, which grades the cycling
// and not merely that one node answers.
func TestSelectedProducerNamesOneNodePerHeight(t *testing.T) {
	_, nodes, schedule := newScheduleFixture(t)

	const heights = 9
	perNode := make([]int, len(nodes))

	for h := int64(1); h <= heights; h++ {
		want := schedule[(h-1)%int64(len(schedule))]

		selected := 0
		for i, n := range nodes {
			got, err := n.SelectedProducer(h)
			if err != nil {
				t.Fatalf("node %d SelectedProducer(%d): %v", i, h, err)
			}
			if got != want {
				t.Errorf("height %d: node %d names %s, want the scheduled producer %s", h, i, got, want)
			}

			yes, err := n.IsSelectedProducer(h)
			if err != nil {
				t.Fatalf("node %d IsSelectedProducer(%d): %v", i, h, err)
			}
			if yes {
				selected++
				perNode[i]++
			}
		}
		if selected != 1 {
			t.Errorf("height %d selects %d of three nodes, want exactly 1", h, selected)
		}
	}

	for i, count := range perNode {
		if count != heights/len(nodes) {
			t.Errorf("node %d is selected at %d of %d heights, want %d", i, count, heights, heights/len(nodes))
		}
	}
}

// TestSelectedProducerIsOpenWithoutARegistry is the zero row: a node with no
// registry names no producer and is selected at every height, so a node that has
// registered no validator keeps producing as it did before the schedule existed.
func TestSelectedProducerIsOpenWithoutARegistry(t *testing.T) {
	genesis := time.Now().Add(-time.Hour)
	n := newTestNode(t, "solo", freeAddr(t), nil, genesis)

	if n.VotingEnabled() {
		t.Fatal("the fixture node has voting attached; this row grades a node without one")
	}

	for h := int64(1); h <= 5; h++ {
		got, err := n.SelectedProducer(h)
		if err != nil {
			t.Fatalf("SelectedProducer(%d) on a node with no registry: %v", h, err)
		}
		if got != "" {
			t.Errorf("SelectedProducer(%d) = %s, want no address", h, got)
		}

		yes, err := n.IsSelectedProducer(h)
		if err != nil {
			t.Fatalf("IsSelectedProducer(%d): %v", h, err)
		}
		if !yes {
			t.Errorf("IsSelectedProducer(%d) = false, want true: the producer rule does not apply without a registry", h)
		}
	}
}

// TestSelectedProducerRefusesHeightZero grades the guard on the index. Height 0
// is genesis, which NewChain builds and no producer appends, and (0-1)%3 is
// negative in Go, so reading the schedule there indexes before the first element
// and panics. The refusal is the read that keeps it a reported error.
func TestSelectedProducerRefusesHeightZero(t *testing.T) {
	_, nodes, _ := newScheduleFixture(t)

	_, err := nodes[0].SelectedProducer(0)
	if err == nil {
		t.Fatal("SelectedProducer(0) returned no error; the index guard did not fire")
	}
	if !strings.Contains(err.Error(), "height 1") {
		t.Errorf("SelectedProducer(0) error = %v, want it to name the first indexed height", err)
	}

	yes, err := nodes[0].IsSelectedProducer(0)
	if err == nil {
		t.Error("IsSelectedProducer(0) returned no error alongside the schedule failure")
	}
	if yes {
		t.Error("IsSelectedProducer(0) = true, want false when the schedule cannot be read")
	}
}
