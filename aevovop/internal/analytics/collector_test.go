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
func seedRegistryNode(t *testing.T, app *pocketbase.PocketBase, nodeID, status string) {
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
	record.Set("reputation_score", 50)
	record.Set("total_validations", 0)
	record.Set("successful_validations", 0)
	record.Set("rewards_earned", 0)
	record.Set("status", status)
	record.Set("last_heartbeat", time.Now())

	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("save registry node %s: %v", nodeID, err)
	}
}

// TestNodeMetricsRefusesARegisteredNode pins the first defect: the collector
// reads a collection named network_nodes, and no migration creates one. A node
// that is registered and online therefore has no metrics, and the public
// endpoint answers 404 for it.
func TestNodeMetricsRefusesARegisteredNode(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_charactest00000000000000000000000000", "online")

	c := NewCollector(app, DefaultCollectorConfig())

	metrics, err := c.GetNodeMetrics(ctx, "val_charactest00000000000000000000000000")
	if err == nil {
		t.Fatalf("expected a refusal for a registered node, got metrics %+v", metrics)
	}
	if !strings.Contains(err.Error(), "node not found") {
		t.Errorf("refusal does not name the missing node: %v", err)
	}
}

// TestNodeCountRefusesAnEmptyStatusFilter pins the second cause on its own. The
// filter here is not empty, so the refusal cannot be the DAO's empty-filter
// check; it can only be the collection name.
func TestNodeCountRefusesAnEmptyStatusFilter(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_charactest00000000000000000000000000", "online")

	c := NewCollector(app, DefaultCollectorConfig())

	count, err := c.getNodeCount(ctx, "online")
	if err == nil {
		t.Fatalf("expected a refusal, got count %d", count)
	}
}

// TestEmptyFilterIsRefusedByTheDAO pins the third defect independently of the
// first: the DAO refuses an empty filter expression even against a collection
// that exists. getNodeCount with no status and getTopNodes both build one, so
// both fail whatever the collection name is.
func TestEmptyFilterIsRefusedByTheDAO(t *testing.T) {
	app := bootstrapApp(t)

	_, err := app.Dao().FindRecordsByFilter("neurosymbolic_nodes", "", "", 10, 0)
	if err == nil {
		t.Fatal("expected the DAO to refuse an empty filter expression")
	}
	if !strings.Contains(err.Error(), "invalid or empty filter expression") {
		t.Errorf("refusal does not name the empty filter: %v", err)
	}
}

// TestTopNodesRefusesAnEmptyFilter pins getTopNodes, which always builds an
// empty filter, so the dashboard's top-node list and the top-performers
// endpoint both fail.
func TestTopNodesRefusesAnEmptyFilter(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	seedRegistryNode(t, app, "val_charactest00000000000000000000000000", "online")

	c := NewCollector(app, DefaultCollectorConfig())

	nodes, err := c.getTopNodes(ctx, 10)
	if err == nil {
		t.Fatalf("expected a refusal, got %d nodes", len(nodes))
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