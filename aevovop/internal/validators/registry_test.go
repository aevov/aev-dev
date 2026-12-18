package validators

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// bootstrapApp creates a PocketBase app on a temporary data directory, runs
// Bootstrap and applies every registered migration, so the validator_keys,
// stakes, wallets and neurosymbolic_nodes collections exist as the running node
// leaves them. The data directory is the temporary one: a test writes no file
// inside the repository.
func bootstrapApp(t *testing.T) *pocketbase.PocketBase {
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

var stakeSeq int

// registerValidator generates one voting key, writes its keystore, registers
// the validator row and its paired network registry row, and creates the wallet
// row a stake is made from. It returns the validator as registered together with
// the keystore, because a vote a validator casts must be signed with the key the
// registry holds its public key for.
func registerValidator(t *testing.T, app *pocketbase.PocketBase, reg *Registry, keystoreDir string) (Validator, *walletstore.KeyStore) {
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
	v, err := reg.Create(ctx, Validator{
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
	if _, err := rewards.NewWalletManager(app).CreateWallet(ctx, v.NodeID, v.PublicKey); err != nil {
		t.Fatalf("create wallet: %v", err)
	}
	return v, ks
}

// writeKeyRow inserts one validator row directly through the dao, bypassing the
// derivation guards Create applies. It exists for the single row Create cannot
// write: a public key already present under an id that is not its derivation,
// which is the state the public-key duplicate guard reads.
func writeKeyRow(t *testing.T, app *pocketbase.PocketBase, id, publicKey, walletAddress string) {
	t.Helper()
	collection, err := app.Dao().FindCollectionByNameOrId(KeysCollection)
	if err != nil {
		t.Fatalf("validator_keys collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("validator_id", id)
	record.Set("public_key", publicKey)
	record.Set("wallet_address", walletAddress)
	record.Set("node_id", id)
	record.Set("created_at", time.Now())
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write validator row: %v", err)
	}
}

// writeStake inserts one stake row for a wallet address. unstaked and slashed
// set the two fields that remove a stake from the active total.
func writeStake(t *testing.T, app *pocketbase.PocketBase, nodeID, wallet string, amount int64, unstaked, slashed bool) {
	t.Helper()
	collection, err := app.Dao().FindCollectionByNameOrId(StakesCollection)
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}
	stakeSeq++
	record := models.NewRecord(collection)
	record.Set("stake_id", fmt.Sprintf("stake_test_%s_%d", wallet[3:19], stakeSeq))
	record.Set("node_id", nodeID)
	record.Set("wallet_address", wallet)
	record.Set("amount", amount)
	record.Set("currency", "AEV")
	record.Set("locked_until", time.Now().AddDate(0, 0, 30))
	record.Set("started_at", time.Now())
	if unstaked {
		record.Set("unstaked_at", time.Now())
	}
	record.Set("slashed", slashed)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write stake: %v", err)
	}
}

// setStakeState rewrites the unstaked_at and slashed fields of the stake rows
// for one wallet, which is how the test moves a validator between the active
// and the inactive total.
func setStakeState(t *testing.T, app *pocketbase.PocketBase, wallet string, unstaked, slashed bool) {
	t.Helper()
	records, err := app.Dao().FindRecordsByFilter(StakesCollection, "wallet_address = {:w}", "-created", 0, 0,
		map[string]interface{}{"w": wallet})
	if err != nil {
		t.Fatalf("read stakes: %v", err)
	}
	for _, rec := range records {
		if unstaked {
			rec.Set("unstaked_at", time.Now())
		} else {
			rec.Set("unstaked_at", nil)
		}
		rec.Set("slashed", slashed)
		if err := app.Dao().SaveRecord(rec); err != nil {
			t.Fatalf("rewrite stake: %v", err)
		}
	}
}

// setNodeStanding rewrites the reputation and status the eligibility rule reads
// from the network registry row.
func setNodeStanding(t *testing.T, app *pocketbase.PocketBase, nodeID string, reputation float64, status string) {
	t.Helper()
	rec, err := app.Dao().FindFirstRecordByFilter(NodesCollection, "node_id = {:id}", map[string]interface{}{"id": nodeID})
	if err != nil || rec == nil {
		t.Fatalf("no network registry row for %s", nodeID)
	}
	rec.Set("reputation_score", reputation)
	rec.Set("status", status)
	if err := app.Dao().SaveRecord(rec); err != nil {
		t.Fatalf("rewrite node standing: %v", err)
	}
}

func findValidator(list []Validator, id string) (Validator, bool) {
	for _, v := range list {
		if v.ID == id {
			return v, true
		}
	}
	return Validator{}, false
}

// TestEligibilityRequiresEveryCondition walks one validator through the four
// ways the rule refuses it: no active stake, an unstaked stake, a slashed stake,
// a suspended network node and a reputation below the floor. Each step names the
// read that fails, so a dropped filter in the stake or node query fails here.
func TestEligibilityRequiresEveryCondition(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()
	minStake := reg.MinimumStake()
	if minStake != rewards.DefaultRewardConfig().MinimumStake {
		t.Fatalf("minimum stake = %d, want the configured %d", minStake, rewards.DefaultRewardConfig().MinimumStake)
	}

	v, _ := registerValidator(t, app, reg, t.TempDir())

	// No stake at all: below the staking minimum.
	eligible, err := reg.Eligible(ctx)
	if err != nil {
		t.Fatalf("Eligible: %v", err)
	}
	if len(eligible) != 0 {
		t.Fatalf("an unstaked validator is eligible: %+v", eligible)
	}
	all, err := reg.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	row, ok := findValidator(all, v.ID)
	if !ok {
		t.Fatalf("registered validator %s is not listed", v.ID)
	}
	if row.Eligible || !strings.Contains(row.Reason, "below the minimum") {
		t.Fatalf("unstaked validator: eligible=%v reason=%q", row.Eligible, row.Reason)
	}

	// An active stake at the minimum admits the validator.
	writeStake(t, app, v.NodeID, v.WalletAddress, minStake, false, false)
	eligible, err = reg.Eligible(ctx)
	if err != nil {
		t.Fatalf("Eligible: %v", err)
	}
	if len(eligible) != 1 || eligible[0].ID != v.ID {
		t.Fatalf("staked validator not eligible: %+v", idsOf(eligible))
	}
	if eligible[0].StakedBaseUnits != minStake {
		t.Fatalf("staked base units = %d, want %d", eligible[0].StakedBaseUnits, minStake)
	}
	if eligible[0].Reputation != DefaultReputation || !eligible[0].Online {
		t.Fatalf("standing not read from the registry row: reputation=%g online=%v", eligible[0].Reputation, eligible[0].Online)
	}

	// An unstaked stake leaves the active total.
	setStakeState(t, app, v.WalletAddress, true, false)
	if row, _ := mustFind(t, reg, ctx, v.ID); row.Eligible || !strings.Contains(row.Reason, "below the minimum") {
		t.Fatalf("unstaked validator is eligible: %+v", row)
	}

	// A slashed stake leaves it too.
	setStakeState(t, app, v.WalletAddress, false, true)
	if row, _ := mustFind(t, reg, ctx, v.ID); row.Eligible || !strings.Contains(row.Reason, "below the minimum") {
		t.Fatalf("slashed validator is eligible: %+v", row)
	}

	// Back to an active stake, then a suspended network node.
	setStakeState(t, app, v.WalletAddress, false, false)
	setNodeStanding(t, app, v.NodeID, DefaultReputation, "suspended")
	row, _ = mustFind(t, reg, ctx, v.ID)
	if row.Eligible || !strings.Contains(row.Reason, "suspended") {
		t.Fatalf("suspended validator is eligible: %+v", row)
	}
	if row.Online {
		t.Fatalf("a suspended node reports online")
	}

	// Online again, then a reputation below the floor.
	setNodeStanding(t, app, v.NodeID, DefaultReputation, StatusOnline)
	setNodeStanding(t, app, v.NodeID, reg.Config().MinReputation-1, StatusOnline)
	row, _ = mustFind(t, reg, ctx, v.ID)
	if row.Eligible || !strings.Contains(row.Reason, "eligibility floor") {
		t.Fatalf("low-reputation validator is eligible: %+v", row)
	}

	// At the floor it is admitted again.
	setNodeStanding(t, app, v.NodeID, reg.Config().MinReputation, StatusOnline)
	if row, _ := mustFind(t, reg, ctx, v.ID); !row.Eligible {
		t.Fatalf("a validator at the reputation floor is not eligible: %+v", row)
	}
}

// TestValidatorWithoutNetworkNodeIsRefused covers the validator whose row exists
// but whose network registry row does not: reputation and status have no source.
func TestValidatorWithoutNetworkNodeIsRefused(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := validatorstore.ValidatorID(ks.PublicKey)
	v, err := reg.Create(ctx, Validator{ID: id, PublicKey: ks.PublicKey, WalletAddress: ks.Address, NodeID: id})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)

	row, _ := mustFind(t, reg, ctx, v.ID)
	if row.Eligible || !strings.Contains(row.Reason, "no network registry node") {
		t.Fatalf("a validator with no registry row is eligible: %+v", row)
	}
}

// TestSelectAndQuorum grades the selection and the approval threshold over the
// eligible set: three eligible validators select three and need three approvals,
// one eligible validator selects nothing and reports the shortfall.
func TestSelectAndQuorum(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	one, _ := registerValidator(t, app, reg, t.TempDir())
	writeStake(t, app, one.NodeID, one.WalletAddress, reg.MinimumStake(), false, false)

	selected, err := reg.Select(ctx, reg.Config().MaxValidators)
	if err == nil {
		t.Fatalf("Select with one eligible validator returned %v, want the shortfall error", selected)
	}
	if !strings.Contains(err.Error(), "insufficient eligible validators") {
		t.Fatalf("Select error = %v, want the shortfall", err)
	}
	quorum, err := reg.Quorum(ctx)
	if err != nil || quorum != 1 {
		t.Fatalf("Quorum with one eligible validator = %d, %v; want 1, nil", quorum, err)
	}

	for i := 0; i < 2; i++ {
		v, _ := registerValidator(t, app, reg, t.TempDir())
		writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)
	}

	selected, err = reg.Select(ctx, reg.Config().MaxValidators)
	if err != nil {
		t.Fatalf("Select with three eligible validators: %v", err)
	}
	if len(selected) != 3 {
		t.Fatalf("selected %d validators, want 3: %v", len(selected), selected)
	}
	quorum, err = reg.Quorum(ctx)
	if err != nil || quorum != 3 {
		t.Fatalf("Quorum over three eligible validators = %d, %v; want 3, nil", quorum, err)
	}

	standings, err := reg.Standings(ctx)
	if err != nil {
		t.Fatalf("Standings: %v", err)
	}
	if len(standings) != 3 {
		t.Fatalf("Standings returned %d rows, want 3", len(standings))
	}
	for _, s := range standings {
		if s.Reputation != DefaultReputation || !s.Online {
			t.Fatalf("standing %s carries reputation %g online %v, want %g and true", s.NodeID, s.Reputation, s.Online, DefaultReputation)
		}
	}
}

// TestAuthorizeVoteRefusesForeignAndIneligible keys grades the membership rule
// a vote must pass: an eligible validator's vote is admitted, a key that is not
// registered is refused, an id that does not derive from its own key is refused,
// and an ineligible validator's vote is refused.
func TestAuthorizeVoteRefusesForeignAndIneligible(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	v, vKeys := registerValidator(t, app, reg, t.TempDir())
	writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)

	// The registered validator's own key. The registry looks a vote up by public
	// key, so signing with a different key never reaches the membership read.
	ownKey, err := vKeys.KeyPair()
	if err != nil {
		t.Fatalf("load the registered voting key: %v", err)
	}
	ownVote, err := chain.SignBlockVote(ownKey, [32]byte{1, 2, 3}, v.ID, chain.VoteApprove)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := reg.AuthorizeVote(ctx, ownVote); err != nil {
		t.Fatalf("an eligible validator's vote was refused: %v", err)
	}

	foreign, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	foreignVote, err := chain.SignBlockVote(foreign, [32]byte{1, 2, 3}, validatorstore.ValidatorID(hex.EncodeToString(foreign.Public)), chain.VoteApprove)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	err = reg.AuthorizeVote(ctx, foreignVote)
	if err == nil || !strings.Contains(err.Error(), "not a registered validator") {
		t.Fatalf("a foreign key's vote was admitted or refused for the wrong reason: %v", err)
	}

	moved := ownVote
	moved.ValidatorID = validatorstore.ValidatorID(hex.EncodeToString(foreign.Public))
	err = reg.AuthorizeVote(ctx, moved)
	if err == nil || !strings.Contains(err.Error(), "does not derive from public key") {
		t.Fatalf("a moved validator id was admitted: %v", err)
	}

	setStakeState(t, app, v.WalletAddress, true, false)
	err = reg.AuthorizeVote(ctx, ownVote)
	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("an ineligible validator's vote was admitted: %v", err)
	}
}

// TestProducerAllowedIsOpenWithoutValidators grades the rule that keeps a node
// with no registered validator behaving as it did before: any producer address is
// allowed, and once a validator is eligible only its own wallet address is.
func TestProducerAllowedIsOpenWithoutValidators(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	allowed, err := reg.ProducerAllowed(ctx, "AEV"+strings.Repeat("0", 40))
	if err != nil || !allowed {
		t.Fatalf("ProducerAllowed with no eligible validator = %v, %v; want true, nil", allowed, err)
	}

	v, _ := registerValidator(t, app, reg, t.TempDir())
	writeStake(t, app, v.NodeID, v.WalletAddress, reg.MinimumStake(), false, false)

	allowed, err = reg.ProducerAllowed(ctx, v.WalletAddress)
	if err != nil || !allowed {
		t.Fatalf("an eligible validator's own address was refused: %v, %v", allowed, err)
	}
	allowed, err = reg.ProducerAllowed(ctx, "AEV"+strings.Repeat("1", 40))
	if err != nil || allowed {
		t.Fatalf("an address outside the eligible set was admitted: %v, %v", allowed, err)
	}
}

// TestCreateRefusesDuplicateIdentity grades the three refusals a second row for
// an existing identity must meet: the same validator id twice, the same public
// key under a second id, and an id that is not the derivation of its own key.
func TestCreateRefusesDuplicateIdentity(t *testing.T) {
	app := bootstrapApp(t)
	reg := NewRegistry(app)
	ctx := context.Background()

	v, _ := registerValidator(t, app, reg, t.TempDir())
	if _, err := reg.Create(ctx, v); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("a second row for %s was accepted: %v", v.ID, err)
	}

	// A key already present under an id that is not its derivation. Create
	// refuses that shape, so the row is written through the dao and the key is
	// then registered under the id it does derive from: the id guard finds
	// nothing and the public-key guard is what must refuse.
	orphan, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	orphanID := "val_" + strings.Repeat("b", 32)
	writeKeyRow(t, app, orphanID, orphan.PublicKey, orphan.Address)

	right := Validator{
		ID:            validatorstore.ValidatorID(orphan.PublicKey),
		PublicKey:     orphan.PublicKey,
		WalletAddress: orphan.Address,
		NodeID:        orphanID,
	}
	if _, err := reg.Create(ctx, right); err == nil || !strings.Contains(err.Error(), "already registered as validator") {
		t.Fatalf("a public key was registered twice: %v", err)
	}

	bad := v
	bad.ID = "val_" + strings.Repeat("a", 32)
	if _, err := reg.Create(ctx, bad); err == nil || !strings.Contains(err.Error(), "does not derive from public key") {
		t.Fatalf("an id that does not derive from its key was accepted: %v", err)
	}
}

func mustFind(t *testing.T, reg *Registry, ctx context.Context, id string) (Validator, bool) {
	t.Helper()
	all, err := reg.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return findValidator(all, id)
}

func idsOf(list []Validator) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		out = append(out, v.ID)
	}
	return out
}
