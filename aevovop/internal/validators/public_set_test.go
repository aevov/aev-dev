package validators

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/walletstore"
)

// setFixture registers count validators over one app, each with an active stake at
// the staking minimum. It returns the registry together with the validators and
// their keystores, because a test reading the export needs the secret keys the
// export must never carry.
func setFixture(t *testing.T, count int) (*Registry, []Validator, []*walletstore.KeyStore) {
	t.Helper()

	app := bootstrapApp(t)
	registry := NewRegistry(app)
	keystoreRoot := t.TempDir()

	registered := make([]Validator, 0, count)
	keystores := make([]*walletstore.KeyStore, 0, count)
	for i := 0; i < count; i++ {
		v, ks := registerValidator(t, app, registry, keystoreRoot)
		writeStake(t, app, v.NodeID, v.WalletAddress, registry.MinimumStake(), false, false)
		registered = append(registered, v)
		keystores = append(keystores, ks)
	}
	return registry, registered, keystores
}

// eligibleIDs returns the validator ids the registry admits, in the order it
// returns them. Two machines holding the same set read the same list here, which
// is what the producer schedule and the divergence check both compare.
func eligibleIDs(t *testing.T, registry *Registry) []string {
	t.Helper()

	eligible, err := registry.Eligible(context.Background())
	if err != nil {
		t.Fatalf("reading the eligible set: %v", err)
	}
	ids := make([]string, 0, len(eligible))
	for _, v := range eligible {
		ids = append(ids, v.ID)
	}
	return ids
}

// scheduleOf returns the producer schedule a registry names.
func scheduleOf(t *testing.T, registry *Registry) []string {
	t.Helper()

	schedule, err := registry.ProducerSchedule(context.Background())
	if err != nil {
		t.Fatalf("reading the producer schedule: %v", err)
	}
	return schedule
}

// countValidatorRows reads how many validator rows this machine holds.
func countValidatorRows(t *testing.T, registry *Registry) int {
	t.Helper()

	records, err := registry.app.Dao().FindRecordsByFilter(KeysCollection, "validator_id != ''", "", 0, 0, nil)
	if err != nil {
		t.Fatalf("reading validator_keys: %v", err)
	}
	return len(records)
}

// mustJSON renders a value for a containment read.
func mustJSON(t *testing.T, value interface{}) string {
	t.Helper()

	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode %T: %v", value, err)
	}
	return string(raw)
}

// copySet returns a fresh copy of an exported set, so one case's edit cannot reach
// the next case's payload.
func copySet(t *testing.T, set PublicValidatorSet) PublicValidatorSet {
	t.Helper()

	var out PublicValidatorSet
	if err := json.Unmarshal([]byte(mustJSON(t, set)), &out); err != nil {
		t.Fatalf("decode the exported set: %v", err)
	}
	return out
}

// TestImportPublicMakesTheTargetAdmitTheSourceSet grades the transfer the
// federation runs: one machine exports its eligible set, another imports it, and
// the second machine admits the same validators in the same order and names the
// same producer for every height. A second import writes no validator row and no
// stake row, because the stake ids the first import wrote are already held.
func TestImportPublicMakesTheTargetAdmitTheSourceSet(t *testing.T) {
	source, _, keystores := setFixture(t, 3)

	exported, err := source.ExportPublic(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if exported.ValidatorCount != 3 || len(exported.Validators) != 3 {
		t.Fatalf("the export counts %d validators and carries %d rows, want 3", exported.ValidatorCount, len(exported.Validators))
	}
	for _, ks := range keystores {
		if strings.Contains(mustJSON(t, exported), ks.SecretKey) {
			t.Fatalf("the exported set carries a validator secret key")
		}
	}

	target := NewRegistry(bootstrapApp(t))
	outcome, err := target.ImportPublic(context.Background(), exported)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if outcome.Imported != 3 || outcome.Unchanged != 0 {
		t.Fatalf("the import wrote %d validator rows and left %d unchanged, want 3 and 0", outcome.Imported, outcome.Unchanged)
	}
	if outcome.StandingsCreated != 3 || outcome.StandingsUpdated != 0 {
		t.Fatalf("the import created %d standings and updated %d, want 3 and 0", outcome.StandingsCreated, outcome.StandingsUpdated)
	}
	if outcome.StakesWritten != 3 || outcome.StakesSkipped != 0 {
		t.Fatalf("the import wrote %d stakes and skipped %d, want 3 and 0", outcome.StakesWritten, outcome.StakesSkipped)
	}

	want := eligibleIDs(t, source)
	got := eligibleIDs(t, target)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("the target admits %v, want the source's %v in the same order", got, want)
	}
	if sourceSchedule, targetSchedule := scheduleOf(t, source), scheduleOf(t, target); strings.Join(targetSchedule, ",") != strings.Join(sourceSchedule, ",") {
		t.Fatalf("the target names %v as producers, want the source's %v", targetSchedule, sourceSchedule)
	}

	again, err := target.ImportPublic(context.Background(), exported)
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if again.Imported != 0 || again.Unchanged != 3 {
		t.Fatalf("the second import wrote %d validator rows and left %d unchanged, want 0 and 3", again.Imported, again.Unchanged)
	}
	if again.StakesWritten != 0 || again.StakesSkipped != 3 {
		t.Fatalf("the second import wrote %d stakes and skipped %d, want 0 and 3", again.StakesWritten, again.StakesSkipped)
	}
	if second := eligibleIDs(t, target); strings.Join(second, ",") != strings.Join(want, ",") {
		t.Fatalf("the second import changed the admitted set to %v, want %v", second, want)
	}
}

// TestImportPublicRefusesAPayloadItCannotReadTheSameWay grades the validation
// pass: a payload a machine could not read the way the source read it is refused
// before any row is written. Each case names the part of the payload that is
// wrong, and after every refusal this machine holds no validator row at all.
//
// Each case imports into a machine of its own. A case that is wrongly accepted
// writes rows, and a shared machine would leave those rows for the next case to
// count, so one wrong acceptance would make every later case read a row count it
// did not write.
func TestImportPublicRefusesAPayloadItCannotReadTheSameWay(t *testing.T) {
	source, _, _ := setFixture(t, 3)
	exported, err := source.ExportPublic(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	cases := []struct {
		name string
		edit func(*PublicValidatorSet)
	}{
		{"an empty set", func(s *PublicValidatorSet) { s.Validators = nil }},
		{"an id that does not derive from the key", func(s *PublicValidatorSet) {
			s.Validators[0].ValidatorID = "val_" + strings.Repeat("0", 32)
		}},
		{"a wallet address that does not derive from the key", func(s *PublicValidatorSet) {
			// The stakes move with the row. Leaving them on the derived address
			// would let the stake-wallet rule refuse the payload and this case
			// would pass without the derivation check ever being read.
			wrong := "AEV" + strings.Repeat("0", 40)
			s.Validators[0].WalletAddress = wrong
			for i := range s.Validators[0].Stakes {
				s.Validators[0].Stakes[i].WalletAddress = wrong
			}
		}},
		{"a reputation above the column bound", func(s *PublicValidatorSet) { s.Validators[0].Reputation = 150 }},
		{"a status the collection does not hold", func(s *PublicValidatorSet) { s.Validators[0].Status = "awake" }},
		{"a stake held by another wallet", func(s *PublicValidatorSet) {
			s.Validators[0].Stakes[0].WalletAddress = "AEV" + strings.Repeat("1", 40)
		}},
		{"a stake with no lock date", func(s *PublicValidatorSet) { s.Validators[0].Stakes[0].LockedUntil = time.Time{} }},
		{"a validator listed twice", func(s *PublicValidatorSet) {
			s.Validators = append(s.Validators, s.Validators[0])
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := copySet(t, exported)
			tc.edit(&set)
			target := NewRegistry(bootstrapApp(t))

			if _, err := target.ImportPublic(context.Background(), set); err == nil {
				t.Fatalf("the import accepted a payload with %s", tc.name)
			}
			if rows := countValidatorRows(t, target); rows != 0 {
				t.Fatalf("the refused import wrote %d validator rows", rows)
			}
		})
	}
}

// TestImportPublicWritesTheSourceStandingOverTheLocalOne grades the reputation
// write. The producer schedule orders by reputation, so a local score that differs
// from the source's names a different producer for some height even when the two
// machines admit the same validator ids. Raising one local score above the
// source's must make the two schedules differ, and re-importing must put them back
// to the same schedule.
func TestImportPublicWritesTheSourceStandingOverTheLocalOne(t *testing.T) {
	source, _, _ := setFixture(t, 3)
	exported, err := source.ExportPublic(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	app := bootstrapApp(t)
	target := NewRegistry(app)
	if _, err := target.ImportPublic(context.Background(), exported); err != nil {
		t.Fatalf("import: %v", err)
	}

	sourceSchedule := scheduleOf(t, source)
	if local := scheduleOf(t, target); strings.Join(local, ",") != strings.Join(sourceSchedule, ",") {
		t.Fatalf("the first import left the target naming %v, want the source's %v", local, sourceSchedule)
	}

	// The last row is the highest validator id, so raising its local score moves
	// it to the front of the schedule and the two orders must part.
	raised := exported.Validators[len(exported.Validators)-1]
	setNodeStanding(t, app, raised.ValidatorID, 90.0, StatusOnline)

	local := scheduleOf(t, target)
	if strings.Join(local, ",") == strings.Join(sourceSchedule, ",") {
		t.Fatalf("raising the local reputation of %s to 90 left the two schedules equal at %v, so this test grades nothing", raised.ValidatorID, local)
	}

	outcome, err := target.ImportPublic(context.Background(), exported)
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if outcome.Unchanged != 3 || outcome.StandingsUpdated != 3 || outcome.StandingsCreated != 0 {
		t.Fatalf("the re-import left %d unchanged, updated %d and created %d standings, want 3, 3 and 0",
			outcome.Unchanged, outcome.StandingsUpdated, outcome.StandingsCreated)
	}
	if local := scheduleOf(t, target); strings.Join(local, ",") != strings.Join(sourceSchedule, ",") {
		t.Fatalf("after the re-import the target names %v, want the source's %v", local, sourceSchedule)
	}
}

// TestImportPublicRefusesAValidatorThisMachineRegisteredDifferently grades the
// conflict reads and the transaction. A payload row whose public material does not
// match the row this machine holds, or whose node id does not match the one the
// eligibility rule reads from that row, is refused; and a refusal part way through
// the payload rolls back the rows the same import already wrote.
func TestImportPublicRefusesAValidatorThisMachineRegisteredDifferently(t *testing.T) {
	source, _, _ := setFixture(t, 3)
	exported, err := source.ExportPublic(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	first := exported.Validators[0]
	second := exported.Validators[1]

	t.Run("public material that does not match", func(t *testing.T) {
		app := bootstrapApp(t)
		target := NewRegistry(app)

		// writeKeyRow bypasses the derivation guards Create applies, which is the
		// only way one row can hold an id and a public key that do not derive.
		other, err := walletstore.Generate()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		writeKeyRow(t, app, first.ValidatorID, other.PublicKey, first.WalletAddress)

		_, err = target.ImportPublic(context.Background(), exported)
		if err == nil {
			t.Fatalf("the import accepted a payload naming different public material for %s", first.ValidatorID)
		}
		if !strings.Contains(err.Error(), "different public material") {
			t.Fatalf("the refusal reads %q, want it to name the public material", err)
		}
	})

	t.Run("a node id the eligibility rule would not read", func(t *testing.T) {
		app := bootstrapApp(t)
		target := NewRegistry(app)
		writeKeyRow(t, app, first.ValidatorID, first.PublicKey, first.WalletAddress)

		record, err := app.Dao().FindFirstRecordByFilter(KeysCollection, "validator_id = {:id}",
			map[string]interface{}{"id": first.ValidatorID})
		if err != nil {
			t.Fatalf("read the validator row: %v", err)
		}
		record.Set("node_id", "node-elsewhere")
		if err := app.Dao().SaveRecord(record); err != nil {
			t.Fatalf("rewrite the node id: %v", err)
		}

		_, err = target.ImportPublic(context.Background(), exported)
		if err == nil {
			t.Fatalf("the import accepted a payload naming another node for %s", first.ValidatorID)
		}
		if !strings.Contains(err.Error(), "node-elsewhere") || !strings.Contains(err.Error(), first.NodeID) {
			t.Fatalf("the refusal reads %q, want it to name both node ids", err)
		}
	})

	t.Run("a conflict part way through rolls the whole import back", func(t *testing.T) {
		app := bootstrapApp(t)
		target := NewRegistry(app)

		// The second payload row conflicts with a row already held, so the first
		// row's write is inside the transaction when the refusal happens.
		other, err := walletstore.Generate()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		writeKeyRow(t, app, second.ValidatorID, other.PublicKey, second.WalletAddress)

		_, err = target.ImportPublic(context.Background(), exported)
		if err == nil {
			t.Fatalf("the import accepted a payload whose second row conflicts")
		}
		if rows := countValidatorRows(t, target); rows != 1 {
			t.Fatalf("the refused import left %d validator rows, want the 1 it found already", rows)
		}
		if ids := eligibleIDs(t, target); len(ids) != 0 {
			t.Fatalf("the refused import made %v eligible", ids)
		}
	})
}
