package server

import (
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/validators"
)

// convergenceFixture registers three validators over one app and one over a second
// app, so two nodes can hold two eligible sets that differ. Both sets are eligible:
// a machine with no eligible validator would report an empty set and the comparison
// would read a length difference rather than a set difference.
func convergenceFixture(t *testing.T) (*validators.Registry, []gateValidator, *validators.Registry, []gateValidator) {
	t.Helper()

	appA := bootstrapRouteApp(t)
	registryA := validators.NewRegistry(appA)
	rootA := t.TempDir()
	specsA := make([]gateValidator, 0, 3)
	for i := 0; i < 3; i++ {
		specsA = append(specsA, gateRegisterValidator(t, appA, registryA, rootA, i))
	}

	appB := bootstrapRouteApp(t)
	registryB := validators.NewRegistry(appB)
	rootB := t.TempDir()
	specsB := []gateValidator{gateRegisterValidator(t, appB, registryB, rootB, 0)}

	return registryA, specsA, registryB, specsB
}

// TestProduceOneAppendsNothingWhenAPeerReportsADifferentValidatorSet grades the
// check that stops production. One machine admits three validators, the other one,
// and both report their set to the peer they connect to. Once each holds the other's
// report neither appends: the two name different producers for some height, so a
// block from either would be refused by the other's registry and the chain would
// carry two blocks at one height.
//
// The second machine's produceOne returns no error as well as no block. It holds one
// eligible validator, so the schedule read that follows the divergence check would
// fail with "insufficient eligible validators"; a nil error is the read that places
// the divergence check ahead of the schedule read.
func TestProduceOneAppendsNothingWhenAPeerReportsADifferentValidatorSet(t *testing.T) {
	registryA, specsA, registryB, specsB := convergenceFixture(t)

	if ids := eligibleValidatorIDs(t, registryA); len(ids) != 3 {
		t.Fatalf("the first machine admits %d validators, want 3", len(ids))
	}
	if ids := eligibleValidatorIDs(t, registryB); len(ids) != 1 {
		t.Fatalf("the second machine admits %d validators, want 1", len(ids))
	}

	addrA, addrB := gateAddr(t), gateAddr(t)

	first := gateService(t, "convergence-source", registryA, specsA[0], addrA, []string{addrB})
	second := gateService(t, "convergence-other", registryB, specsB[0], addrB, nil)

	// The listening node starts first. Start dials its peers once and does not
	// retry a peer that is down, so starting the dialer first would leave the two
	// nodes with no session between them and no report to compare.
	if err := second.Node().Start(); err != nil {
		t.Fatalf("start the second node: %v", err)
	}
	defer second.Node().Stop()
	if err := first.Node().Start(); err != nil {
		t.Fatalf("start the source node: %v", err)
	}
	defer first.Node().Stop()

	waitForGate(t, 20*time.Second, func() bool {
		return first.Node().SessionCount() >= 1 && second.Node().SessionCount() >= 1
	}, "the two nodes to connect")

	waitForGate(t, 20*time.Second, func() bool {
		return first.Node().PeerValidatorSetCount() >= 1 && second.Node().PeerValidatorSetCount() >= 1
	}, "each node to hold the validator set its peer reported")

	services := []*ChainService{first, second}
	for _, svc := range services {
		diverged, err := svc.Node().ValidatorSetsDiverge()
		if err != nil {
			t.Fatalf("reading the divergence for %s: %v", svc.Node().NodeID(), err)
		}
		if !diverged {
			t.Fatalf("%s does not read divergence while its eligible set differs from the peer's", svc.Node().NodeID())
		}
	}

	for _, svc := range services {
		block, err := svc.produceOne()
		if err != nil {
			t.Fatalf("%s produceOne while diverged: %v", svc.Node().NodeID(), err)
		}
		if block != nil {
			t.Fatalf("%s appended height %d while its eligible set differs from the peer's", svc.Node().NodeID(), block.Height)
		}
		if got := svc.Node().TipHeight(); got != 0 {
			t.Fatalf("%s tip is %d after a declined tick, want 0", svc.Node().NodeID(), got)
		}
	}
}

// TestProduceOneAppendsWhenEveryPeerReportsTheSameValidatorSet is the control for
// the test above. Two nodes over one registry report the same three ids, so the
// divergence check declines nothing and the producer schedule decides: the node the
// schedule does not name at height 1 declines, and the node it names appends the
// block. Without this control the test above could pass for a fixture that never
// connects, or for a check that stops every node.
func TestProduceOneAppendsWhenEveryPeerReportsTheSameValidatorSet(t *testing.T) {
	registry, specs, schedule := gateFixture(t)

	addrA, addrB := gateAddr(t), gateAddr(t)
	selectedSpec := specFor(t, specs, scheduledAddress(schedule, 1))
	declinedSpec := specFor(t, specs, scheduledAddress(schedule, 2))

	selected := gateService(t, "convergence-same-selected", registry, selectedSpec, addrA, []string{addrB})
	declined := gateService(t, "convergence-same-declined", registry, declinedSpec, addrB, nil)

	// The node holding no peers starts first, for the reason the test above names:
	// a dial made before the peer listens is not retried.
	if err := declined.Node().Start(); err != nil {
		t.Fatalf("start the declined node: %v", err)
	}
	defer declined.Node().Stop()
	if err := selected.Node().Start(); err != nil {
		t.Fatalf("start the selected node: %v", err)
	}
	defer selected.Node().Stop()

	waitForGate(t, 20*time.Second, func() bool {
		return selected.Node().SessionCount() >= 1 && declined.Node().SessionCount() >= 1
	}, "the two nodes to connect")

	waitForGate(t, 20*time.Second, func() bool {
		return selected.Node().PeerValidatorSetCount() >= 1 && declined.Node().PeerValidatorSetCount() >= 1
	}, "each node to hold the validator set its peer reported")

	for _, svc := range []*ChainService{selected, declined} {
		diverged, err := svc.Node().ValidatorSetsDiverge()
		if err != nil {
			t.Fatalf("reading the divergence for %s: %v", svc.Node().NodeID(), err)
		}
		if diverged {
			t.Fatalf("%s reads divergence while both nodes hold the same eligible set", svc.Node().NodeID())
		}
	}

	// The node the schedule does not name declines first, while no block exists on
	// either chain, so its decline is read before a relay can move its tip.
	block, err := declined.produceOne()
	if err != nil {
		t.Fatalf("the declined node produceOne at height 1: %v", err)
	}
	if block != nil {
		t.Fatalf("the node holding %s produced a block although height 1 names %s",
			declinedSpec.Address, scheduledAddress(schedule, 1))
	}
	if got := declined.Node().TipHeight(); got != 0 {
		t.Fatalf("the declined node tip is %d, want 0", got)
	}

	block, err = selected.produceOne()
	if err != nil {
		t.Fatalf("the selected node produceOne at height 1: %v", err)
	}
	if block == nil {
		t.Fatalf("height 1 names %s, held by %s, but nothing was produced",
			scheduledAddress(schedule, 1), selectedSpec.Address)
	}
	if block.Height != 1 {
		t.Fatalf("produced a block at height %d, want 1", block.Height)
	}
	if block.ProducerAddress != scheduledAddress(schedule, 1) {
		t.Fatalf("the block carries producer %s, want the scheduled %s", block.ProducerAddress, scheduledAddress(schedule, 1))
	}
}
