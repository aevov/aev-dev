package analytics

import (
	"context"
	"strings"
	"testing"
	"time"

	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/migrate"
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

// TestUptimeIsAFabricatedConstant pins the two constants that reach a public
// JSON field. Neither reads the database, so the published uptime does not
// depend on the node's state at all.
func TestUptimeIsAFabricatedConstant(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	systemUptime, err := c.calculateUptime(ctx)
	if err != nil {
		t.Fatalf("calculateUptime: %v", err)
	}
	if systemUptime != 99.5 {
		t.Errorf("system uptime = %v, want the fabricated 99.5", systemUptime)
	}

	nodeUptime, err := c.calculateNodeUptime(ctx, "val_charactest00000000000000000000000000")
	if err != nil {
		t.Fatalf("calculateNodeUptime: %v", err)
	}
	if nodeUptime != 98.0 {
		t.Errorf("node uptime = %v, want the fabricated 98.0", nodeUptime)
	}
}

// TestRecordedMetricIsNotReadBack separates the write side from the read side.
// Recording a metric stores a row, and reading that same metric back returns 0,
// so the stub is on the read path and not in the collection.
func TestRecordedMetricIsNotReadBack(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())

	if err := c.RecordCounter(ctx, "charactest_requests", CategorySystem, 42, nil); err != nil {
		t.Fatalf("record counter: %v", err)
	}

	stored, err := app.Dao().FindRecordsByFilter(
		"system_analytics",
		"name = {:name}",
		"",
		10,
		0,
		map[string]interface{}{"name": "charactest_requests"},
	)
	if err != nil {
		t.Fatalf("read back the stored metric: %v", err)
	}
	if len(stored) != 1 {
		t.Fatalf("stored metric rows = %d, want 1", len(stored))
	}
	if got := stored[0].GetFloat("value"); got != 42 {
		t.Fatalf("stored value = %v, want 42", got)
	}

	read, err := c.getMetricValue(ctx, "charactest_requests", CategorySystem, AggregationSum)
	if err != nil {
		t.Fatalf("getMetricValue: %v", err)
	}
	if read != 0.0 {
		t.Fatalf("read-back = %v, want the stub's 0.0", read)
	}
}