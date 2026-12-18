package analytics

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/migrate"
	"github.com/pocketbase/pocketbase/tools/types"
)

// bootstrapApp creates a PocketBase app on a temporary data directory, runs
// Bootstrap and applies every registered migration, so the collections the
// collector reads exist with the same schema the running node publishes. The
// data directory is the temporary one: a test writes no file inside the
// repository.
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

// seedRegistryNode writes one neurosymbolic_nodes row with the same fields and
// the same field names validators.Registry.EnsureNetworkNode writes, so the test
// reads the collection the running node produces rather than one invented here.
func seedRegistryNode(t *testing.T, app *pocketbase.PocketBase, nodeID, status string, reputation float64) {
	t.Helper()

	collection, err := app.Dao().FindCollectionByNameOrId("neurosymbolic_nodes")
	if err != nil {
		t.Fatalf("registry collection: %v", err)
	}

	record := models.NewRecord(collection)
	record.Set("node_id", nodeID)
	record.Set("node_type", "validator")
	record.Set("public_key", strings.Repeat("ab", 32))
	record.Set("capabilities", `["block_vote"]`)
	record.Set("metadata", `{"validator_id":"`+nodeID+`"}`)
	record.Set("reputation_score", reputation)
	record.Set("total_validations", 0)
	record.Set("successful_validations", 0)
	record.Set("rewards_earned", 0)
	record.Set("status", status)
	record.Set("last_heartbeat", time.Now())

	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save registry node %s: %v", nodeID, err)
	}
}

// TestNodeMetricsReadsARegisteredNode: a node the registry holds has metrics,
// and the two fields the collector reads from the row come from the columns the
// registry writes. Before the correction this refused every node, because the
// collector read a collection named network_nodes that no migration creates.
func TestNodeMetricsReadsARegisteredNode(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000000", "online", 50)

	c := NewCollector(app, DefaultCollectorConfig())

	metrics, err := c.GetNodeMetrics(ctx, "val_acceptance000000000000000000000000000")
	if err != nil {
		t.Fatalf("GetNodeMetrics on a registered node: %v", err)
	}
	if metrics.NodeID != "val_acceptance000000000000000000000000000" {
		t.Errorf("node_id = %q, want the registered id", metrics.NodeID)
	}
	if metrics.ReputationScore != 50 {
		t.Errorf("reputation_score = %v, want 50 from the registry row", metrics.ReputationScore)
	}
	if metrics.LastSeen.IsZero() {
		t.Error("last_seen is zero, so the collector did not read last_heartbeat")
	}
}

// TestNodeCountCountsRegistryNodes: the count reads the collection the registry
// writes, and the count of every row is not refused. Before the correction both
// failed, the first on the collection name and the second on the empty filter.
func TestNodeCountCountsRegistryNodes(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000000", "online", 50)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000001", "offline", 30)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000002", "suspended", 10)

	c := NewCollector(app, DefaultCollectorConfig())

	cases := []struct {
		status string
		want   int
	}{
		{"", 3},
		{"online", 1},
		{"offline", 1},
		{"suspended", 1},
		{"maintenance", 0},
	}
	for _, tc := range cases {
		got, err := c.getNodeCount(ctx, tc.status)
		if err != nil {
			t.Fatalf("getNodeCount(%q): %v", tc.status, err)
		}
		if got != tc.want {
			t.Errorf("getNodeCount(%q) = %d, want %d", tc.status, got, tc.want)
		}
	}
}

// TestEmptyFilterIsRefusedByTheDAO pins the constraint the count and list
// predicates exist to satisfy: PocketBase refuses an empty filter expression even
// against a collection that exists. If this stops holding, the predicates in
// getNodeCount and getTopNodes are dead weight; if the DAO starts refusing a
// predicate that holds for every row, those functions fail again.
func TestEmptyFilterIsRefusedByTheDAO(t *testing.T) {
	app := bootstrapApp(t)

	_, err := app.Dao().FindRecordsByFilter("neurosymbolic_nodes", "", "", 10, 0)
	if err == nil {
		t.Fatal("expected the DAO to refuse an empty filter expression")
	}
	if !strings.Contains(err.Error(), "invalid or empty filter expression") {
		t.Errorf("refusal does not name the empty filter: %v", err)
	}

	counted, err := app.Dao().FindRecordsByFilter("neurosymbolic_nodes", "id != ''", "", 10, 0)
	if err != nil {
		t.Fatalf("the DAO refuses the predicate used for an all-row count: %v", err)
	}
	if len(counted) != 0 {
		t.Errorf("empty database counted %d rows, want 0", len(counted))
	}
}

// TestTopNodesListsRegistryNodesByReputation: the dashboard's top-node list and
// the top-performers endpoint read rows sorted by descending reputation. Before
// the correction getTopNodes built an empty filter and was refused.
func TestTopNodesListsRegistryNodesByReputation(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000002", "online", 10)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000000", "online", 80)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000001", "online", 45)

	c := NewCollector(app, DefaultCollectorConfig())

	nodes, err := c.getTopNodes(ctx, 10)
	if err != nil {
		t.Fatalf("getTopNodes: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("top nodes = %d, want 3", len(nodes))
	}

	want := []string{
		"val_acceptance000000000000000000000000000",
		"val_acceptance000000000000000000000000001",
		"val_acceptance000000000000000000000000002",
	}
	for i, id := range want {
		if nodes[i].NodeID != id {
			t.Errorf("top nodes[%d] = %q, want %q", i, nodes[i].NodeID, id)
		}
	}
	if nodes[0].ReputationScore != 80 {
		t.Errorf("top reputation = %v, want 80", nodes[0].ReputationScore)
	}
}

// seedStoredBlock writes one chain_blocks row through the same three fields
// ChainStore.Append writes. The created column is the wall clock the dao stamps
// on insert, which is what the uptime derivation counts.
func seedStoredBlock(t *testing.T, app *pocketbase.PocketBase, height int64, created time.Time) {
	t.Helper()

	collection, err := app.Dao().FindCollectionByNameOrId("chain_blocks")
	if err != nil {
		t.Fatalf("chain_blocks collection: %v", err)
	}

	record := models.NewRecord(collection)
	record.Set("height", height)
	record.Set("hash", strings.Repeat("0123456789abcdef", 4))
	record.Set("block", `{"Height":`+strconv.FormatInt(height, 10)+`}`)
	record.Set("created", created.UTC().Format(types.DefaultDateLayout))

	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save block at height %d: %v", height, err)
	}
}

// TestUptimeReadsStoredBlocksAndNoConstant: system uptime is the share of the
// trailing block slots the chain filled, and per-node uptime is the recorded
// metric. A chain with no stored block reads 0 and not an error, because a node
// that has not produced a block has filled no slots and the getters now return a
// failed read instead of a zero, so a refusal here would turn
// /analytics/metrics into an error for every fresh node; a chain whose blocks
// fill every elapsed slot reads 100 rather than the 99.5 and 98.0 constants; and
// a node with no recorded metric reads 0 rather than 98.0.
func TestUptimeReadsStoredBlocksAndNoConstant(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	empty, err := c.calculateUptime(ctx)
	if err != nil {
		t.Fatalf("calculateUptime on a chain with no stored block: %v", err)
	}
	if empty != 0 {
		t.Errorf("uptime with no stored block = %v, want 0", empty)
	}

	system, err := c.GetSystemMetrics(ctx)
	if err != nil {
		t.Fatalf("GetSystemMetrics on a chain with no stored block: %v", err)
	}
	if system.Uptime != 0 {
		t.Errorf("published uptime with no stored block = %v, want 0", system.Uptime)
	}

	nodeUptime, err := c.calculateNodeUptime(ctx, "val_acceptance000000000000000000000000000")
	if err != nil {
		t.Fatalf("calculateNodeUptime: %v", err)
	}
	if nodeUptime != 0 {
		t.Errorf("node uptime = %v, want 0 while nothing records node_uptime", nodeUptime)
	}

	// Six blocks 6 seconds apart fill the 5 slots the 30-second span holds, so
	// the read is 100. Two blocks 30 seconds apart would leave 3 slots empty and
	// read 40, which the next test covers.
	now := time.Now().UTC()
	for i := int64(0); i < 6; i++ {
		seedStoredBlock(t, app, i+1, now.Add(-time.Duration(5-i)*6*time.Second))
	}

	blocks, err := c.calculateUptime(ctx)
	if err != nil {
		t.Fatalf("calculateUptime: %v", err)
	}
	if blocks != 100 {
		t.Errorf("uptime with a block in every elapsed slot = %v, want 100", blocks)
	}
}

// TestUptimeCountsAMissingSlot: rows spread far apart leave slots empty, and the
// read reports the share that is filled. Ten rows one minute apart cover 9
// minutes, which holds 90 slots at the 6-second cadence, so the read is a share
// near 11 percent. The same ten rows one second apart would cover 9 seconds and
// 1 slot, and read 100, so the read fails if the cadence or the window stops
// being applied.
func TestUptimeCountsAMissingSlot(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	now := time.Now().UTC()
	for i := int64(0); i < 10; i++ {
		seedStoredBlock(t, app, i+1, now.Add(-time.Duration(i)*time.Minute))
	}

	uptime, err := c.calculateUptime(ctx)
	if err != nil {
		t.Fatalf("calculateUptime: %v", err)
	}
	if uptime < 5 || uptime > 20 {
		t.Errorf("uptime = %v, want a share near 11 percent for 10 rows across 90 slots", uptime)
	}
}

// seedDistributedReward writes one reward_distributions row the way the
// calculator leaves it after the distributor confirms it: amount in base units
// and distributed_at set. amount_aev and recipient_node, the two columns
// 1700000001 published, stay unset because the runtime never writes them.
func seedDistributedReward(t *testing.T, app *pocketbase.PocketBase, distributionID, nodeID string, baseAmount int64) {
	t.Helper()

	collection, err := app.Dao().FindCollectionByNameOrId("reward_distributions")
	if err != nil {
		t.Fatalf("reward collection: %v", err)
	}

	record := models.NewRecord(collection)
	record.Set("distribution_id", distributionID)
	record.Set("node_id", nodeID)
	record.Set("reward_type", "validation")
	record.Set("status", "distributed")
	record.Set("amount", baseAmount)
	record.Set("base_amount", baseAmount)
	record.Set("currency", "AEV")
	record.Set("calculated_at", time.Now().UTC().Format(time.RFC3339))
	record.Set("distributed_at", time.Now().UTC().Format(time.RFC3339))
	record.Set("transaction_id", "tx_acceptance")

	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save reward distribution %s: %v", distributionID, err)
	}
}

// seedOpenStake writes one stakes row with no unstaked_at, the form
// StakingManager.StoreStake leaves on an open stake.
func seedOpenStake(t *testing.T, app *pocketbase.PocketBase, stakeID, nodeID string, baseAmount int64) {
	t.Helper()

	collection, err := app.Dao().FindCollectionByNameOrId("stakes")
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}

	record := models.NewRecord(collection)
	record.Set("stake_id", stakeID)
	record.Set("node_id", nodeID)
	record.Set("wallet_address", "AEV"+strings.Repeat("cd", 20))
	record.Set("amount", baseAmount)
	record.Set("currency", "AEV")
	record.Set("started_at", time.Now().UTC().Format(time.RFC3339))
	record.Set("locked_until", time.Now().UTC().Add(720*time.Hour).Format(time.RFC3339))
	record.Set("slashed", false)

	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save stake %s: %v", stakeID, err)
	}
}

// TestSystemMetricsReadSeededState is unit C's acceptance read: on a database
// holding three online registry nodes and one confirmed reward, the published
// system and network metrics carry those numbers instead of the zeros and
// constants the getters used to return. Before the corrections active_nodes was
// 0 (the collector counted a collection no migration creates),
// total_rewards_issued was 0 (a reward was distributed), network_health was 0
// and average_reputation read a recorded metric nothing writes.
func TestSystemMetricsReadSeededState(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()

	seedRegistryNode(t, app, "val_acceptance000000000000000000000000000", "online", 10)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000001", "online", 45)
	seedRegistryNode(t, app, "val_acceptance000000000000000000000000002", "online", 80)
	seedDistributedReward(t, app, "dist_acceptance", "val_acceptance000000000000000000000000000", 10_100_000)
	seedOpenStake(t, app, "stake_acceptance", "val_acceptance000000000000000000000000000", 100_000_000)

	c := NewCollector(app, DefaultCollectorConfig())

	system, err := c.GetSystemMetrics(ctx)
	if err != nil {
		t.Fatalf("GetSystemMetrics: %v", err)
	}
	if system.ActiveNodes != 3 {
		t.Errorf("active_nodes = %d, want 3 from the registry rows", system.ActiveNodes)
	}
	if system.TotalRewardsIssued != 10.1 {
		t.Errorf("total_rewards_issued = %v, want 10.1 AEV from 10100000 base units", system.TotalRewardsIssued)
	}
	if system.ActiveStakes != 1 {
		t.Errorf("active_stakes = %d, want 1", system.ActiveStakes)
	}

	network, err := c.GetNetworkMetrics(ctx)
	if err != nil {
		t.Fatalf("GetNetworkMetrics: %v", err)
	}
	if network.TotalNodes != 3 || network.OnlineNodes != 3 {
		t.Errorf("total_nodes = %d, online_nodes = %d, want 3 and 3", network.TotalNodes, network.OnlineNodes)
	}
	if network.NetworkHealth != 100 {
		t.Errorf("network_health = %v, want 100 when every registered node is online", network.NetworkHealth)
	}
	if network.AverageReputation != 45 {
		t.Errorf("average_reputation = %v, want 45 from the three registry rows", network.AverageReputation)
	}

	rewards, err := c.GetRewardMetrics(ctx)
	if err != nil {
		t.Fatalf("GetRewardMetrics: %v", err)
	}
	if rewards.TotalRewardsDistributed != 10.1 {
		t.Errorf("total_rewards_distributed = %v, want 10.1 AEV", rewards.TotalRewardsDistributed)
	}
	if rewards.PendingRewards != 0 {
		t.Errorf("pending_rewards = %v, want 0 when every row is confirmed", rewards.PendingRewards)
	}
	if rewards.AverageRewardAmount != 10.1 {
		t.Errorf("average_reward_amount = %v, want 10.1 over 1 distributed row", rewards.AverageRewardAmount)
	}
	if rewards.TotalStaked != 100 {
		t.Errorf("total_staked = %v, want 100 AEV from 100000000 base units", rewards.TotalStaked)
	}
}

// TestRecordedMetricIsReadBack: a metric recorded through the collector is
// returned by the collector. Before unit B this read 0.0 for a row that was
// stored, because getMetricValue returned a constant.
func TestRecordedMetricIsReadBack(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	if err := c.RecordCounter(ctx, "acceptance_requests", CategorySystem, 42, nil); err != nil {
		t.Fatalf("record counter: %v", err)
	}

	sum, err := c.getMetricValue(ctx, "acceptance_requests", CategorySystem, AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValue sum: %v", err)
	}
	if sum != 42 {
		t.Errorf("sum = %v, want 42", sum)
	}

	count, err := c.getMetricValue(ctx, "acceptance_requests", CategorySystem, AggregationCount)
	if err != nil {
		t.Fatalf("getMetricValue count: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %v, want 1", count)
	}
}

// TestMetricAggregationAveragesAndSumsEveryRow: three recorded rows read back
// as their sum, their average and their count, so the aggregation is applied to
// the rows and not to a single one.
func TestMetricAggregationAveragesAndSumsEveryRow(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	for _, v := range []float64{10, 20, 60} {
		if err := c.RecordCounter(ctx, "acceptance_latency", CategorySystem, v, nil); err != nil {
			t.Fatalf("record counter %v: %v", v, err)
		}
	}

	sum, err := c.getMetricValue(ctx, "acceptance_latency", CategorySystem, AggregationSum)
	if err != nil {
		t.Fatalf("sum: %v", err)
	}
	if sum != 90 {
		t.Errorf("sum = %v, want 90", sum)
	}

	avg, err := c.getMetricValue(ctx, "acceptance_latency", CategorySystem, AggregationAvg)
	if err != nil {
		t.Fatalf("avg: %v", err)
	}
	if avg != 30 {
		t.Errorf("avg = %v, want 30", avg)
	}
}

// TestUnrecordedMetricReadsZeroWithoutError: a name nothing recorded reads 0 and
// returns no error, so a missing metric is not reported as a failure.
func TestUnrecordedMetricReadsZeroWithoutError(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	value, err := c.getMetricValue(ctx, "acceptance_never_recorded", CategorySystem, AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValue: %v", err)
	}
	if value != 0 {
		t.Errorf("value = %v, want 0", value)
	}
}

// TestUnknownAggregationIsRefused: an aggregation the package does not
// implement returns an error rather than 0, so an unsupported request is visible
// instead of publishing a number that was never computed. A row is recorded
// first because applyAggregation returns 0 with no error for an empty set, and
// that short circuit is before the switch that refuses the name.
func TestUnknownAggregationIsRefused(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	if err := c.RecordCounter(ctx, "acceptance_requests", CategorySystem, 1, nil); err != nil {
		t.Fatalf("record counter: %v", err)
	}

	if _, err := c.getMetricValue(ctx, "acceptance_requests", CategorySystem, AggregationFunc("median")); err == nil {
		t.Fatal("expected an unknown aggregation to be refused")
	}
}

// TestLabelledMetricIsMatchedByNodeID: the per-node reads filter on the labels
// map a metric was recorded with. A row recorded without labels holds "null" and
// matches nothing, and a different node's label does not match either.
func TestLabelledMetricIsMatchedByNodeID(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	const target = "val_acceptance000000000000000000000000000"
	if err := c.RecordCounter(ctx, "acceptance_node_requests", CategoryNode, 7,
		map[string]string{"node_id": target}); err != nil {
		t.Fatalf("record labelled counter: %v", err)
	}
	if err := c.RecordCounter(ctx, "acceptance_node_requests", CategoryNode, 100,
		map[string]string{"node_id": "val_someone_else"}); err != nil {
		t.Fatalf("record other-node counter: %v", err)
	}
	if err := c.RecordCounter(ctx, "acceptance_node_requests", CategoryNode, 5, nil); err != nil {
		t.Fatalf("record unlabelled counter: %v", err)
	}

	matched, err := c.getMetricValueWithLabel(ctx, "acceptance_node_requests", CategoryNode, "node_id", target, AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValueWithLabel: %v", err)
	}
	if matched != 7 {
		t.Errorf("matched sum = %v, want 7 from the target node's row only", matched)
	}

	other, err := c.getMetricValueWithLabel(ctx, "acceptance_node_requests", CategoryNode, "node_id", "val_someone_else", AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValueWithLabel other: %v", err)
	}
	if other != 100 {
		t.Errorf("other node sum = %v, want 100", other)
	}

	absent, err := c.getMetricValueWithLabel(ctx, "acceptance_node_requests", CategoryNode, "node_id", "val_never_seen", AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValueWithLabel absent: %v", err)
	}
	if absent != 0 {
		t.Errorf("absent node sum = %v, want 0", absent)
	}
}

// TestRecentRateDividesByTheWindow: the rate is the sum over the trailing window
// divided by the window in seconds, and a row outside the window is not counted.
// The older row is the control: including it would read 18.65 instead of 2, so
// the read fails if the window filter stops matching or stops excluding.
func TestRecentRateDividesByTheWindow(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	recent := time.Now()
	if err := c.RecordMetric(ctx, &Metric{
		Name: "acceptance_requests_total", Type: MetricTypeCounter, Category: CategorySystem,
		Value: 120, Timestamp: recent,
	}); err != nil {
		t.Fatalf("record in-window counter: %v", err)
	}
	if err := c.RecordMetric(ctx, &Metric{
		Name: "acceptance_requests_total", Type: MetricTypeCounter, Category: CategorySystem,
		Value: 999, Timestamp: recent.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("record out-of-window counter: %v", err)
	}

	rate, err := c.getRecentRate(ctx, "acceptance_requests_total", CategorySystem, 60)
	if err != nil {
		t.Fatalf("getRecentRate: %v", err)
	}
	if rate != 2 {
		t.Errorf("rate = %v, want 120 over 60 seconds = 2, which excludes the 999 row an hour old", rate)
	}

	if _, err := c.getRecentRate(ctx, "acceptance_requests_total", CategorySystem, 0); err == nil {
		t.Error("expected a zero window to be refused")
	}
}

// TestAGetterReportsAFailedReadInsteadOfZero: a read that fails is returned, not
// published as a zero. Two collections are deleted from a migrated database, so
// reads the getters make cannot succeed: the storage and system getters must
// return an error naming the collection rather than a metrics struct of zeros,
// the dashboard must fail with them, and the top-node list must fail rather than
// drop a registry row whose metrics could not be read. Before this change every
// read error was discarded with _ and the endpoints published 0 for a collection
// that could not be read at all.
func TestAGetterReportsAFailedReadInsteadOfZero(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	seedRegistryNode(t, app, "val_acceptance000000000000000000000000000", "online", 50)

	for _, name := range []string{"storage_chunks", "reward_distributions"} {
		collection, err := app.Dao().FindCollectionByNameOrId(name)
		if err != nil {
			t.Fatalf("find %s: %v", name, err)
		}
		if err := app.Dao().DeleteCollection(collection); err != nil {
			t.Fatalf("delete %s: %v", name, err)
		}
	}

	storage, err := c.GetStorageMetrics(ctx)
	if err == nil {
		t.Fatalf("GetStorageMetrics on a missing collection returned %v instead of an error", storage)
	}
	if !strings.Contains(err.Error(), "storage_chunks") {
		t.Errorf("the error does not name the collection that could not be read: %v", err)
	}

	if system, err := c.GetSystemMetrics(ctx); err == nil {
		t.Errorf("GetSystemMetrics on a missing collection returned %v instead of an error", system)
	}

	if dashboard, err := c.GetDashboardData(ctx); err == nil {
		t.Errorf("GetDashboardData on a missing collection returned %v instead of an error", dashboard)
	}

	top, err := c.getTopNodes(ctx, 10)
	if err == nil {
		t.Fatalf("getTopNodes with a node whose rewards could not be read returned %d nodes instead of an error", len(top))
	}
	if !strings.Contains(err.Error(), "reward_distributions") {
		t.Errorf("the top-node error does not name the collection that could not be read: %v", err)
	}
}

// TestARecordedMetricReportsAFailedWriteInsteadOfSuccess: the write path looked
// the collection up and returned nil when the lookup failed, so
// POST /analytics/record answered success for a metric that was never stored.
// The collection is deleted here because a write that cannot find its table is
// the failure this row grades, and no other input produces it.
func TestARecordedMetricReportsAFailedWriteInsteadOfSuccess(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	collection, err := app.Dao().FindCollectionByNameOrId("system_analytics")
	if err != nil {
		t.Fatalf("find system_analytics: %v", err)
	}
	if err := app.Dao().DeleteCollection(collection); err != nil {
		t.Fatalf("delete system_analytics: %v", err)
	}

	err = c.RecordMetric(ctx, &Metric{
		Name:      "requests_total",
		Type:      MetricTypeCounter,
		Category:  CategorySystem,
		Value:     5,
		Timestamp: time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("RecordMetric with the collection deleted returned nil instead of an error")
	}
	if !strings.Contains(err.Error(), "system_analytics") {
		t.Errorf("the error does not name the collection that could not be written: %v", err)
	}
}
