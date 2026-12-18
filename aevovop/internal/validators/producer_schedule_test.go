package validators

import (
	"context"
	"sort"
	"strings"
	"testing"
)

// TestProducerScheduleNamesTheSelectedWalletAddresses grades the schedule a
// producer gate reads. With one eligible validator the selection rule reports
// its shortfall, which is the same refusal Select makes. With three, the
// schedule holds three wallet addresses in the order SelectValidators produces:
// all three start at DefaultReputation, so the order falls to validator id
// ascending, which is the order List already returns. Raising one validator's
// reputation above the other two moves it to the front, so the order is read
// from reputation and not from the database's row order. With no eligible
// validator the schedule is empty, the reading that leaves the producer rule
// unapplied.
func TestProducerScheduleNamesTheSelectedWalletAddresses(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	one, _ := registerValidator(t, app, reg, t.TempDir())
	writeStake(t, app, one.NodeID, one.WalletAddress, reg.MinimumStake(), false, false)

	schedule, err := reg.ProducerSchedule(ctx)
	if err == nil {
		t.Fatalf("ProducerSchedule with one eligible validator returned %v, want the shortfall error", schedule)
	}
	if !strings.Contains(err.Error(), "insufficient eligible validators") {
		t.Fatalf("ProducerSchedule error = %v, want the shortfall the selection rule reports", err)
	}
	if len(schedule) != 0 {
		t.Fatalf("ProducerSchedule returned %d addresses alongside the shortfall, want none", len(schedule))
	}

	later := make([]Validator, 0, 2)
	for i := 0; i < 2; i++ {
		v, _ := registerValidator(t, app, reg, t.TempDir())
		writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)
		later = append(later, v)
	}

	schedule, err = reg.ProducerSchedule(ctx)
	if err != nil {
		t.Fatalf("ProducerSchedule over three eligible validators: %v", err)
	}
	if len(schedule) != 3 {
		t.Fatalf("schedule holds %d addresses, want 3: %v", len(schedule), schedule)
	}

	eligible, err := reg.Eligible(ctx)
	if err != nil {
		t.Fatalf("Eligible: %v", err)
	}
	for i, v := range eligible {
		if schedule[i] != v.WalletAddress {
			t.Errorf("schedule[%d] = %s, want %s: at the default reputation the order falls to validator id ascending",
				i, schedule[i], v.WalletAddress)
		}
	}

	raised := later[1]
	setNodeStanding(t, app, raised.NodeID, 90.0, StatusOnline)
	schedule, err = reg.ProducerSchedule(ctx)
	if err != nil {
		t.Fatalf("ProducerSchedule after the reputation change: %v", err)
	}
	if len(schedule) != 3 {
		t.Fatalf("schedule holds %d addresses after the reputation change, want 3: %v", len(schedule), schedule)
	}
	if schedule[0] != raised.WalletAddress {
		t.Errorf("schedule[0] = %s, want %s: reputation 90 is above the other two at %g",
			schedule[0], raised.WalletAddress, DefaultReputation)
	}

	// The schedule is a permutation of the eligible wallet addresses: no address
	// repeats and none is missing, so a dropped validator cannot produce twice.
	want := make([]string, 0, len(eligible))
	for _, v := range eligible {
		want = append(want, v.WalletAddress)
	}
	got := make([]string, len(schedule))
	copy(got, schedule)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("schedule addresses %v are not the eligible wallet addresses %v", schedule, want)
	}

	// Unstaking the raised validator drops the set below the floor of three, so
	// the schedule reports the shortfall rather than a partial order.
	setStakeState(t, app, raised.WalletAddress, true, false)
	schedule, err = reg.ProducerSchedule(ctx)
	if err == nil {
		t.Fatalf("ProducerSchedule with two eligible validators returned %v, want the shortfall error", schedule)
	}
	if !strings.Contains(err.Error(), "insufficient eligible validators") {
		t.Fatalf("ProducerSchedule error after the unstake = %v, want the shortfall", err)
	}
}

// TestProducerScheduleIsEmptyWithoutEligibleValidators is the zero row: with no
// validator eligible the schedule is empty and no error, which is what lets a
// node that has registered nothing keep producing. A schedule that reported an
// error here would stop every solo node.
func TestProducerScheduleIsEmptyWithoutEligibleValidators(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	schedule, err := reg.ProducerSchedule(ctx)
	if err != nil {
		t.Fatalf("ProducerSchedule with no validators: %v", err)
	}
	if len(schedule) != 0 {
		t.Fatalf("ProducerSchedule returned %d addresses with no validators, want none: %v", len(schedule), schedule)
	}

	// A registered but unstaked validator leaves the eligible set empty too, so
	// the rule stays unapplied rather than refusing.
	v, _ := registerValidator(t, app, reg, t.TempDir())
	writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)
	setStakeState(t, app, v.WalletAddress, true, false)

	schedule, err = reg.ProducerSchedule(ctx)
	if err != nil {
		t.Fatalf("ProducerSchedule with one unstaked validator: %v", err)
	}
	if len(schedule) != 0 {
		t.Fatalf("ProducerSchedule returned %d addresses for an unstaked validator, want none: %v", len(schedule), schedule)
	}
}
