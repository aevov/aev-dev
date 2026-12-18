package rewards_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/rewards"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// bootstrapApp creates a PocketBase app on a temporary data directory, runs
// Bootstrap and applies every registered migration, so the wallets, stakes,
// transactions, neurosymbolic_nodes and reward_distributions collections exist
// as the running node leaves them. The data directory is the temporary one: a
// test writes no file inside the repository.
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

func publicKeyFor(nodeID string) string {
	sum := sha256.Sum256([]byte("reward-test:" + nodeID))
	return hex.EncodeToString(sum[:])
}

// addNode writes the network registry row a reward calculation reads its
// reputation and status from.
func addNode(t *testing.T, app *pocketbase.PocketBase, nodeID string, reputation float64, status string) {
	t.Helper()
	collection, err := app.Dao().FindCollectionByNameOrId("neurosymbolic_nodes")
	if err != nil {
		t.Fatalf("node collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("node_id", nodeID)
	record.Set("public_key", publicKeyFor(nodeID))
	record.Set("reputation_score", reputation)
	record.Set("status", status)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save node row: %v", err)
	}
}

type testNode struct {
	NodeID  string
	Address string
}

// setupNode creates the wallet, the network registry row and, when stakeAmount
// is positive, funds the wallet and opens a stake from it.
func setupNode(t *testing.T, app *pocketbase.PocketBase, nodeID string, reputation float64, status string, stakeAmount int64) testNode {
	t.Helper()
	ctx := context.Background()
	addNode(t, app, nodeID, reputation, status)

	wallets := rewards.NewWalletManager(app)
	wallet, err := wallets.CreateWallet(ctx, nodeID, publicKeyFor(nodeID))
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}

	if stakeAmount > 0 {
		if err := wallets.UpdateBalance(ctx, wallet.Address, stakeAmount, false); err != nil {
			t.Fatalf("fund wallet: %v", err)
		}
		config := rewards.DefaultRewardConfig()
		transactions := rewards.NewTransactionManager(app, wallets, config)
		staking := rewards.NewStakingManager(app, wallets, transactions, config)
		if _, err := staking.CreateStake(ctx, &rewards.StakeRequest{
			NodeID:        nodeID,
			WalletAddress: wallet.Address,
			Amount:        stakeAmount,
			LockDays:      30,
		}); err != nil {
			t.Fatalf("create stake: %v", err)
		}
	}

	return testNode{NodeID: nodeID, Address: wallet.Address}
}

func newCalculator(app *pocketbase.PocketBase) *rewards.Calculator {
	return rewards.NewCalculator(app, rewards.DefaultRewardConfig())
}

func newDistributor(app *pocketbase.PocketBase) (*rewards.Distributor, *rewards.WalletManager) {
	config := rewards.DefaultRewardConfig()
	wallets := rewards.NewWalletManager(app)
	transactions := rewards.NewTransactionManager(app, wallets, config)
	calculator := rewards.NewCalculator(app, config)
	return rewards.NewDistributor(app, calculator, wallets, transactions), wallets
}

func findRewardRow(t *testing.T, app *pocketbase.PocketBase, distributionID string) *models.Record {
	t.Helper()
	record, err := app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"distribution_id = {:distributionID}",
		map[string]interface{}{"distributionID": distributionID},
	)
	if err != nil {
		t.Fatalf("reward row %s not found: %v", distributionID, err)
	}
	return record
}

// TestCalculateRewardsARegisteredNode is the characterization read: a node the
// registry holds as online with the reputation and the stake the minimum asks
// for must calculate, and the amount is the product of the three rates the
// configuration names — base 10 AQ for validation, the 80-100 reputation band at
// 1.5, and a 100 AQ stake at 0.01 — so 15,000,000 base units plus 150,000.
func TestCalculateRewardsARegisteredNode(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	setupNode(t, app, "node-eligible", 80, "online", 100*rewards.BaseUnitsPerAEV)

	resp, err := newCalculator(app).Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: "node-eligible",
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if !resp.Eligible {
		t.Fatalf("calculation refused: %s", resp.Reason)
	}
	if resp.Reward == nil {
		t.Fatal("no reward in the response")
	}
	if got, want := resp.Reward.BaseAmount, int64(10*rewards.BaseUnitsPerAEV); got != want {
		t.Errorf("base amount = %d, want %d", got, want)
	}
	if got, want := resp.Reward.Amount, int64(15150000); got != want {
		t.Errorf("amount = %d, want %d", got, want)
	}
	if resp.Reward.ID == "" {
		t.Error("reward carries no id")
	}
	if resp.Reward.CalculatedAt.IsZero() {
		t.Error("reward carries no calculation time")
	}
}

// TestStoreRewardReadsBackInBaseUnits stores a calculated reward and reads the
// row back by its distribution id. The amount columns hold integer base units
// and the retained amount_aev column stays at 0, which is the reading that
// distinguishes the two amount columns: the runtime writes base units, and the
// AEV column the record keeps for its published schema is not written.
func TestStoreRewardReadsBackInBaseUnits(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	setupNode(t, app, "node-store", 80, "online", 100*rewards.BaseUnitsPerAEV)

	calculator := newCalculator(app)
	resp, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID:   "node-store",
		Type:     rewards.RewardTypeValidation,
		Metadata: map[string]interface{}{"quality": "high"},
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if !resp.Eligible {
		t.Fatalf("calculation refused: %s", resp.Reason)
	}
	if err := calculator.StoreReward(ctx, resp.Reward); err != nil {
		t.Fatalf("store reward: %v", err)
	}

	row := findRewardRow(t, app, resp.Reward.ID)
	if got, want := row.GetString("node_id"), "node-store"; got != want {
		t.Errorf("node_id = %q, want %q", got, want)
	}
	if got, want := row.GetString("reward_type"), string(rewards.RewardTypeValidation); got != want {
		t.Errorf("reward_type = %q, want %q", got, want)
	}
	for _, column := range []string{"amount", "base_amount", "bonus_amount"} {
		got, err := rewards.RecordInt64(row, column)
		if err != nil {
			t.Errorf("column %s: %v", column, err)
			continue
		}
		want := resp.Reward.Amount
		switch column {
		case "base_amount":
			want = resp.Reward.BaseAmount
		case "bonus_amount":
			want = resp.Reward.BonusAmount
		}
		if got != want {
			t.Errorf("%s = %d, want %d", column, got, want)
		}
	}
	if got := row.GetString("status"); got != "pending" {
		t.Errorf("status = %q, want %q", got, "pending")
	}
	if got := row.GetString("currency"); got != "AEV" {
		t.Errorf("currency = %q, want %q", got, "AEV")
	}
	aev, err := rewards.RecordInt64(row, "amount_aev")
	if err != nil {
		t.Errorf("amount_aev read: %v", err)
	} else if aev != 0 {
		t.Errorf("amount_aev = %d, want 0: the runtime writes base units into amount", aev)
	}
}

// TestCalculateRefusesANodeWithNoRegistryRow names the refusal instead of
// defaulting: a node with no network registry row has no reputation to multiply
// and no status to admit it.
func TestCalculateRefusesANodeWithNoRegistryRow(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()

	resp, err := newCalculator(app).Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: "node-absent",
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if resp.Eligible {
		t.Fatal("a node with no registry row was made eligible")
	}
	if !strings.Contains(resp.Reason, "no network registry node") {
		t.Errorf("reason = %q, want it to name the missing registry row", resp.Reason)
	}
	if resp.Reward != nil {
		t.Error("a refused calculation returned a reward")
	}
}

// TestCalculateRefusesANodeThatIsNotOnline applies the registry's rule: only a
// node the registry holds online earns. Two refused nodes carry two different
// statuses, and each refusal must name its own. A single shared message would
// satisfy either node and would also satisfy this test while refusing every
// node, so the reason is read for the status the test set, not for a word
// common to both.
func TestCalculateRefusesANodeThatIsNotOnline(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	setupNode(t, app, "node-suspended", 80, "suspended", 0)
	setupNode(t, app, "node-maintenance", 80, "maintenance", 0)

	for _, status := range []string{"suspended", "maintenance"} {
		nodeID := "node-" + status
		resp, err := newCalculator(app).Calculate(ctx, &rewards.RewardCalculationRequest{
			NodeID: nodeID,
			Type:   rewards.RewardTypeValidation,
		})
		if err != nil {
			t.Fatalf("calculate %s: %v", nodeID, err)
		}
		if resp.Eligible {
			t.Errorf("%s was made eligible", nodeID)
		}
		if !strings.Contains(resp.Reason, "online") {
			t.Errorf("%s: reason = %q, want it to name the status the registry holds and the status wanted", nodeID, resp.Reason)
		}
		if !strings.Contains(resp.Reason, status) {
			t.Errorf("%s: reason = %q, want it to name the status this node holds", nodeID, resp.Reason)
		}
	}
}

// TestSlashedStakeAddsNoBonus reads the stake bonus from active stakes only. A
// stake that was slashed keeps no unstaked_at, so the unstaked filter alone does
// not exclude it: 1000 AQ staked and half slashed leaves 500 AQ marked slashed,
// and that amount must contribute nothing. The unslashed comparison node stakes
// the same 1000 AQ and earns the 0.1 bonus the configuration names.
func TestSlashedStakeAddsNoBonus(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	stake := int64(1000) * rewards.BaseUnitsPerAEV

	setupNode(t, app, "node-slashed", 80, "online", stake)
	setupNode(t, app, "node-active", 80, "online", stake)

	wallets := rewards.NewWalletManager(app)
	config := rewards.DefaultRewardConfig()
	transactions := rewards.NewTransactionManager(app, wallets, config)
	staking := rewards.NewStakingManager(app, wallets, transactions, config)

	stakes, err := staking.GetNodeStakes(ctx, "node-slashed", false)
	if err != nil {
		t.Fatalf("read stakes: %v", err)
	}
	if len(stakes) != 1 {
		t.Fatalf("stakes = %d, want 1", len(stakes))
	}
	if err := staking.SlashStake(ctx, stakes[0].ID, 0.5, "test slash"); err != nil {
		t.Fatalf("slash stake: %v", err)
	}

	calculator := newCalculator(app)
	slashed, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: "node-slashed",
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate slashed: %v", err)
	}
	if !slashed.Eligible {
		t.Fatalf("slashed node refused: %s", slashed.Reason)
	}
	if got, want := slashed.Reward.Amount, int64(15000000); got != want {
		t.Errorf("slashed amount = %d, want %d with no stake bonus", got, want)
	}

	active, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: "node-active",
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate active: %v", err)
	}
	if !active.Eligible {
		t.Fatalf("active node refused: %s", active.Reason)
	}
	if got, want := active.Reward.Amount, int64(16500000); got != want {
		t.Errorf("active amount = %d, want %d with the 0.1 stake bonus", got, want)
	}
}

// TestCooldownReadsTheMostRecentReward stores two rewards of one type in an
// order where the older calculation was written first. The cooldown must read the
// newer of the two, so the second calculation is refused; a read that takes the
// first row it finds returns the older one and allows a reward inside the window.
func TestCooldownReadsTheMostRecentReward(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	setupNode(t, app, "node-cooldown", 80, "online", 0)

	calculator := newCalculator(app)
	older := time.Now().Add(-2 * time.Hour)
	newer := time.Now()

	for _, at := range []time.Time{older, newer} {
		reward := &rewards.Reward{
			ID:           "reward_" + at.Format("150405"),
			NodeID:       "node-cooldown",
			Type:         rewards.RewardTypePatternSubmission,
			Amount:       5 * rewards.BaseUnitsPerAEV,
			BaseAmount:   5 * rewards.BaseUnitsPerAEV,
			Currency:     "AEV",
			CalculatedAt: at,
		}
		if err := calculator.StoreReward(ctx, reward); err != nil {
			t.Fatalf("store reward at %s: %v", at, err)
		}
	}

	resp, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: "node-cooldown",
		Type:   rewards.RewardTypePatternSubmission,
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if resp.Eligible {
		t.Fatal("a calculation inside the cooldown window was allowed")
	}
	if !strings.Contains(resp.Reason, "cooldown") {
		t.Errorf("reason = %q, want it to name the cooldown", resp.Reason)
	}
	if resp.NextEligible == nil {
		t.Fatal("no next eligible time in the refusal")
	}
	want := newer.Add(time.Hour)
	if diff := resp.NextEligible.Sub(want); diff > time.Minute || diff < -time.Minute {
		t.Errorf("next eligible = %s, want about %s", resp.NextEligible.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}

// TestDistributeCreditsTheWalletAndMarksTheRow distributes one stored reward:
// the node wallet rises by exactly the reward amount, the transaction is a
// confirmed reward transaction, and the row leaves pending for distributed with
// its timestamp and transaction id.
func TestDistributeCreditsTheWalletAndMarksTheRow(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	node := setupNode(t, app, "node-distribute", 80, "online", 0)

	calculator := newCalculator(app)
	resp, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: node.NodeID,
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if !resp.Eligible {
		t.Fatalf("calculation refused: %s", resp.Reason)
	}
	if err := calculator.StoreReward(ctx, resp.Reward); err != nil {
		t.Fatalf("store reward: %v", err)
	}

	wallets := rewards.NewWalletManager(app)
	before, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance: %v", err)
	}

	distributor, _ := newDistributor(app)
	dist, err := distributor.Distribute(ctx, &rewards.DistributionRequest{
		RewardIDs: []string{resp.Reward.ID},
	})
	if err != nil {
		t.Fatalf("distribute: %v", err)
	}
	if dist.SuccessfulRewards != 1 || dist.FailedRewards != 0 {
		t.Errorf("successful = %d, failed = %d, want 1 and 0; errors %v", dist.SuccessfulRewards, dist.FailedRewards, dist.Errors)
	}
	if dist.TotalAmount != resp.Reward.Amount {
		t.Errorf("total amount = %d, want %d", dist.TotalAmount, resp.Reward.Amount)
	}

	after, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance: %v", err)
	}
	if delta := after.Balance - before.Balance; delta != resp.Reward.Amount {
		t.Errorf("balance rose by %d, want %d", delta, resp.Reward.Amount)
	}

	row := findRewardRow(t, app, resp.Reward.ID)
	if got := row.GetString("status"); got != "distributed" {
		t.Errorf("status = %q, want %q", got, "distributed")
	}
	if got := row.GetString("transaction_id"); got == "" {
		t.Error("no transaction id recorded on the reward row")
	}
	if row.GetDateTime("distributed_at").IsZero() {
		t.Error("no distributed_at recorded on the reward row")
	}

	tx, err := app.Dao().FindFirstRecordByFilter("transactions", "transaction_id = {:id}",
		map[string]interface{}{"id": row.GetString("transaction_id")})
	if err != nil {
		t.Fatalf("transaction row: %v", err)
	}
	if got := tx.GetString("type"); got != string(rewards.TransactionTypeReward) {
		t.Errorf("transaction type = %q, want %q", got, rewards.TransactionTypeReward)
	}
	if got := tx.GetString("status"); got != string(rewards.TransactionStatusConfirmed) {
		t.Errorf("transaction status = %q, want %q", got, rewards.TransactionStatusConfirmed)
	}
	amount, err := rewards.RecordInt64(tx, "amount")
	if err != nil {
		t.Fatalf("transaction amount: %v", err)
	}
	if amount != resp.Reward.Amount {
		t.Errorf("transaction amount = %d, want %d", amount, resp.Reward.Amount)
	}
}

// TestDistributeWithNothingPending returns zero counts and no error, which is
// the reading a caller distinguishes from a failure.
func TestDistributeWithNothingPending(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	distributor, _ := newDistributor(app)

	byID, err := distributor.Distribute(ctx, &rewards.DistributionRequest{
		RewardIDs: []string{"reward_does_not_exist"},
	})
	if err != nil {
		t.Fatalf("distribute by id: %v", err)
	}
	if byID.TotalRewards != 0 || byID.SuccessfulRewards != 0 || byID.FailedRewards != 0 {
		t.Errorf("counts = %d/%d/%d, want 0/0/0", byID.TotalRewards, byID.SuccessfulRewards, byID.FailedRewards)
	}

	auto, err := distributor.AutoDistribute(ctx)
	if err != nil {
		t.Fatalf("auto distribute: %v", err)
	}
	if auto.TotalRewards != 0 || auto.SuccessfulRewards != 0 {
		t.Errorf("auto counts = %d/%d, want 0/0", auto.TotalRewards, auto.SuccessfulRewards)
	}
}

// TestAutoDistributeFindsPendingRewards stores one reward and lets the automatic
// path find it: the pending read must return the row and credit the wallet.
func TestAutoDistributeFindsPendingRewards(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	node := setupNode(t, app, "node-auto", 80, "online", 0)

	calculator := newCalculator(app)
	resp, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
		NodeID: node.NodeID,
		Type:   rewards.RewardTypeValidation,
	})
	if err != nil {
		t.Fatalf("calculate: %v", err)
	}
	if !resp.Eligible {
		t.Fatalf("calculation refused: %s", resp.Reason)
	}
	if err := calculator.StoreReward(ctx, resp.Reward); err != nil {
		t.Fatalf("store reward: %v", err)
	}

	wallets := rewards.NewWalletManager(app)
	before, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance: %v", err)
	}

	distributor, _ := newDistributor(app)
	dist, err := distributor.AutoDistribute(ctx)
	if err != nil {
		t.Fatalf("auto distribute: %v", err)
	}
	if dist.SuccessfulRewards != 1 {
		t.Errorf("successful = %d, want 1; errors %v", dist.SuccessfulRewards, dist.Errors)
	}

	after, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance: %v", err)
	}
	if delta := after.Balance - before.Balance; delta != resp.Reward.Amount {
		t.Errorf("balance rose by %d, want %d", delta, resp.Reward.Amount)
	}

	row := findRewardRow(t, app, resp.Reward.ID)
	if got := row.GetString("status"); got != "distributed" {
		t.Errorf("status = %q, want %q", got, "distributed")
	}
}

// TestRewardHistoryTotals sums the distributed rewards of one node over a period
// and groups them by type.
func TestRewardHistoryTotals(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	node := setupNode(t, app, "node-history", 80, "online", 0)

	calculator := newCalculator(app)
	distributor, _ := newDistributor(app)

	total := int64(0)
	for _, rewardType := range []rewards.RewardType{rewards.RewardTypeValidation, rewards.RewardTypeValidation} {
		resp, err := calculator.Calculate(ctx, &rewards.RewardCalculationRequest{
			NodeID: node.NodeID,
			Type:   rewardType,
		})
		if err != nil {
			t.Fatalf("calculate: %v", err)
		}
		if !resp.Eligible {
			t.Fatalf("calculation refused: %s", resp.Reason)
		}
		if err := calculator.StoreReward(ctx, resp.Reward); err != nil {
			t.Fatalf("store reward: %v", err)
		}
		total += resp.Reward.Amount
	}

	if _, err := distributor.AutoDistribute(ctx); err != nil {
		t.Fatalf("auto distribute: %v", err)
	}

	history, err := distributor.GetRewardHistory(ctx, node.NodeID, "month", 100)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if history.RewardCount != 2 {
		t.Errorf("reward count = %d, want 2", history.RewardCount)
	}
	if history.TotalRewards != total {
		t.Errorf("total rewards = %d, want %d", history.TotalRewards, total)
	}
	if got := history.RewardsByType[rewards.RewardTypeValidation]; got != total {
		t.Errorf("validation total = %d, want %d", got, total)
	}
	if history.LastReward == nil {
		t.Error("no last reward in the history")
	}
}

// TestMigrationAddsTheBaseUnitColumns proves migration 1700000010 on its own,
// without going through the runtime that reads these columns. A key outside the
// collection schema is dropped when the record is saved, so the row below is
// written through the dao with the nine names 1700000001 never declared and read
// back through a filter on one of them. Before the migration the write stores
// nothing and the filter fails with "invalid or empty filter expression".
func TestMigrationAddsTheBaseUnitColumns(t *testing.T) {
	app := bootstrapApp(t)

	collection, err := app.Dao().FindCollectionByNameOrId("reward_distributions")
	if err != nil {
		t.Fatalf("reward collection: %v", err)
	}

	calculatedAt := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	record := models.NewRecord(collection)
	record.Set("distribution_id", "dist_column_check")
	record.Set("node_id", "node-columns")
	record.Set("reward_type", "pattern_submission")
	record.Set("status", "pending")
	record.Set("amount", int64(15150000))
	record.Set("base_amount", int64(15000000))
	record.Set("bonus_amount", int64(150000))
	record.Set("multiplier", 1.01)
	record.Set("currency", "AEV")
	record.Set("calculated_at", calculatedAt.Format(time.RFC3339))
	record.Set("distributed_at", "")
	record.Set("transaction_id", "tx_column_check")
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save reward row: %v", err)
	}

	got, err := app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": "node-columns"},
	)
	if err != nil {
		t.Fatalf("read the row back by node_id: %v", err)
	}

	for _, want := range []struct {
		field string
		value int64
	}{
		{"amount", 15150000},
		{"base_amount", 15000000},
		{"bonus_amount", 150000},
		{"amount_aev", 0},
	} {
		stored, err := rewards.RecordInt64(got, want.field)
		if err != nil {
			t.Errorf("%s: %v", want.field, err)
			continue
		}
		if stored != want.value {
			t.Errorf("%s = %d, want %d", want.field, stored, want.value)
		}
	}

	if multiplier := got.GetFloat("multiplier"); multiplier != 1.01 {
		t.Errorf("multiplier = %v, want 1.01", multiplier)
	}
	for field, want := range map[string]string{
		"currency":       "AEV",
		"transaction_id": "tx_column_check",
		"reward_type":    "pattern_submission",
		"status":         "pending",
		"distributed_at": "",
	} {
		if stored := got.GetString(field); stored != want {
			t.Errorf("%s = %q, want %q", field, stored, want)
		}
	}
	if stamp := got.GetDateTime("calculated_at"); stamp.IsZero() || !stamp.Time().Equal(calculatedAt) {
		t.Errorf("calculated_at = %v, want %v", stamp.Time(), calculatedAt)
	}

	// The runtime writes five reward types the published list does not hold, so
	// the select list must carry both vocabularies. A value absent from the list
	// is a schema the runtime and the published surface disagree about.
	options, ok := collection.Schema.GetFieldByName("reward_type").Options.(*schema.SelectOptions)
	if !ok {
		t.Fatalf("reward_type options have type %T, want *schema.SelectOptions", collection.Schema.GetFieldByName("reward_type").Options)
	}
	for _, value := range []string{
		"pattern_contribution", "model_improvement", "validation", "storage_provision",
		"inference_execution", "network_participation", "pattern_submission",
		"uptime", "referral", "bonus", "penalty",
	} {
		seen := false
		for _, held := range options.Values {
			if held == value {
				seen = true
				break
			}
		}
		if !seen {
			t.Errorf("reward_type list %q does not hold %q", options.Values, value)
		}
	}
}

// TestDistributeRefusesANonPositiveAmount distributes a stored reward whose amount
// is zero. The refusal is counted and named, and the wallet does not move: a
// distribution that credited nothing must not read as a success, and the count of
// failures is the reading a caller distinguishes from a distribution that ran.
func TestDistributeRefusesANonPositiveAmount(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	node := setupNode(t, app, "node-zero", 80, "online", 0)

	reward := &rewards.Reward{
		ID:           "reward_zero_amount",
		NodeID:       node.NodeID,
		Type:         rewards.RewardTypeValidation,
		Amount:       0,
		BaseAmount:   0,
		BonusAmount:  0,
		Currency:     "AEV",
		CalculatedAt: time.Now(),
	}
	if err := newCalculator(app).StoreReward(ctx, reward); err != nil {
		t.Fatalf("store reward: %v", err)
	}

	wallets := rewards.NewWalletManager(app)
	before, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance: %v", err)
	}

	distributor, _ := newDistributor(app)
	dist, err := distributor.Distribute(ctx, &rewards.DistributionRequest{
		RewardIDs: []string{reward.ID},
	})
	if err != nil {
		t.Fatalf("distribute: %v", err)
	}
	if dist.TotalRewards != 1 {
		t.Errorf("total rewards = %d, want 1", dist.TotalRewards)
	}
	if dist.SuccessfulRewards != 0 {
		t.Errorf("successful = %d, want 0", dist.SuccessfulRewards)
	}
	if dist.FailedRewards != 1 {
		t.Errorf("failed = %d, want 1", dist.FailedRewards)
	}
	if dist.TotalAmount != 0 {
		t.Errorf("total amount = %d, want 0", dist.TotalAmount)
	}
	if len(dist.Errors) != 1 || !strings.Contains(dist.Errors[0], "non-positive") {
		t.Errorf("errors = %v, want one naming the non-positive amount", dist.Errors)
	}

	after, err := wallets.GetBalance(ctx, node.Address)
	if err != nil {
		t.Fatalf("read balance after: %v", err)
	}
	if after.Balance != before.Balance {
		t.Errorf("balance moved from %d to %d on a refused distribution", before.Balance, after.Balance)
	}

	row := findRewardRow(t, app, reward.ID)
	if got := row.GetString("status"); got != "pending" {
		t.Errorf("status = %q, want the row to stay pending", got)
	}
}
