package analytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Collector collects and stores metrics
type Collector struct {
	app    *pocketbase.PocketBase
	config *MetricsCollectorConfig
	mu     sync.RWMutex
	cache  map[string]*Metric
}

// NewCollector creates a new metrics collector
func NewCollector(app *pocketbase.PocketBase, config *MetricsCollectorConfig) *Collector {
	if config == nil {
		config = DefaultCollectorConfig()
	}

	return &Collector{
		app:    app,
		config: config,
		cache:  make(map[string]*Metric),
	}
}

// DefaultCollectorConfig returns default collector configuration
func DefaultCollectorConfig() *MetricsCollectorConfig {
	return &MetricsCollectorConfig{
		CollectionInterval: 1 * time.Minute,
		RetentionPeriod:    30 * 24 * time.Hour, // 30 days
		EnableAggregation:  true,
		EnableAlerts:       true,
		MaxMetricsPerBatch: 1000,
	}
}

// RecordMetric records a single metric
func (c *Collector) RecordMetric(ctx context.Context, metric *Metric) error {
	if metric.ID == "" {
		metric.ID = c.generateMetricID(metric)
	}

	if metric.Timestamp.IsZero() {
		metric.Timestamp = time.Now()
	}

	// Cache metric
	c.mu.Lock()
	c.cache[metric.ID] = metric
	c.mu.Unlock()

	// Store metric
	return c.storeMetric(ctx, metric)
}

// RecordCounter records a counter metric
func (c *Collector) RecordCounter(ctx context.Context, name string, category MetricCategory, value float64, labels map[string]string) error {
	return c.RecordMetric(ctx, &Metric{
		Name:      name,
		Type:      MetricTypeCounter,
		Category:  category,
		Value:     value,
		Labels:    labels,
		Timestamp: time.Now(),
	})
}

// RecordGauge records a gauge metric
func (c *Collector) RecordGauge(ctx context.Context, name string, category MetricCategory, value float64, unit string, labels map[string]string) error {
	return c.RecordMetric(ctx, &Metric{
		Name:      name,
		Type:      MetricTypeGauge,
		Category:  category,
		Value:     value,
		Unit:      unit,
		Labels:    labels,
		Timestamp: time.Now(),
	})
}

// GetSystemMetrics retrieves current system metrics
func (c *Collector) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	metrics := &SystemMetrics{
		LastUpdated: time.Now(),
	}

	// No code in the node counts an API request or times one, so these five read
	// the recorded metrics and stay 0 until something records them.
	totalRequests, _ := c.getMetricValue(ctx, "requests_total", CategorySystem, AggregationSum)
	metrics.TotalRequests = int64(totalRequests)

	successRequests, _ := c.getMetricValue(ctx, "requests_success", CategorySystem, AggregationSum)
	metrics.SuccessfulRequests = int64(successRequests)

	metrics.FailedRequests = metrics.TotalRequests - metrics.SuccessfulRequests

	avgLatency, _ := c.getMetricValue(ctx, "request_latency", CategorySystem, AggregationAvg)
	metrics.AverageLatency = avgLatency

	rps, _ := c.getRecentRate(ctx, "requests_total", CategorySystem, 60)
	metrics.RequestsPerSecond = rps

	activeNodes, _ := c.getNodeCount(ctx, "online")
	metrics.ActiveNodes = activeNodes

	// Bytes the chunk manager wrote. used_storage has no counterpart: the chunk
	// collection holds one row per chunk and no used-against-total split.
	totalStorage, _ := c.sumFloatColumn("storage_chunks", "", "", nil, "size_bytes")
	metrics.TotalStorage = int64(totalStorage)

	usedStorage, _ := c.getMetricValue(ctx, "storage_used", CategoryStorage, AggregationSum)
	metrics.UsedStorage = int64(usedStorage)

	// Rewards the distributor confirmed, in AEV.
	totalRewards, _ := c.sumBaseUnitsColumn("reward_distributions", "distributed_at != ''", "", nil, "amount")
	metrics.TotalRewardsIssued = totalRewards

	activeStakes, _ := c.getStakeCount(ctx, false)
	metrics.ActiveStakes = activeStakes

	// One row per round the consensus engine recorded.
	consensusRounds, _ := c.countRows("consensus_validations", "", "", nil)
	metrics.ConsensusRoundsTotal = int64(consensusRounds)

	uptime, _ := c.calculateUptime(ctx)
	metrics.Uptime = uptime

	return metrics, nil
}

// GetNodeMetrics retrieves metrics for a specific node
func (c *Collector) GetNodeMetrics(ctx context.Context, nodeID string) (*NodeMetrics, error) {
	metrics := &NodeMetrics{
		NodeID: nodeID,
	}

	// Get node info from database
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"neurosymbolic_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, fmt.Errorf("node not found: %w", err)
	}

	metrics.ReputationScore = record.GetFloat("reputation_score")
	metrics.LastSeen = record.GetDateTime("last_heartbeat").Time()

	// Get request count
	requestCount, _ := c.getMetricValueWithLabel(ctx, "node_requests", CategoryNode, "node_id", nodeID, AggregationSum)
	metrics.RequestCount = int64(requestCount)

	// Calculate success rate
	successCount, _ := c.getMetricValueWithLabel(ctx, "node_success", CategoryNode, "node_id", nodeID, AggregationSum)
	if metrics.RequestCount > 0 {
		metrics.SuccessRate = (successCount / float64(metrics.RequestCount)) * 100
	}

	// Average latency
	avgLatency, _ := c.getMetricValueWithLabel(ctx, "node_latency", CategoryNode, "node_id", nodeID, AggregationAvg)
	metrics.AverageLatency = avgLatency

	// Total rewards
	totalRewards, _ := c.getTotalRewardsForNode(ctx, nodeID)
	metrics.TotalRewardsEarned = totalRewards

	// Validations
	validations, _ := c.getMetricValueWithLabel(ctx, "validations_completed", CategoryNode, "node_id", nodeID, AggregationSum)
	metrics.ValidationsCompleted = int64(validations)

	// Storage provided
	storageProvided, _ := c.getMetricValueWithLabel(ctx, "storage_provided", CategoryNode, "node_id", nodeID, AggregationSum)
	metrics.StorageProvided = int64(storageProvided)

	// Inference executed
	inferenceCount, _ := c.getMetricValueWithLabel(ctx, "inference_executed", CategoryNode, "node_id", nodeID, AggregationSum)
	metrics.InferenceExecuted = int64(inferenceCount)

	// Calculate uptime
	uptime, _ := c.calculateNodeUptime(ctx, nodeID)
	metrics.Uptime = uptime

	return metrics, nil
}

// GetDashboardData retrieves comprehensive dashboard data
func (c *Collector) GetDashboardData(ctx context.Context) (*DashboardData, error) {
	dashboard := &DashboardData{
		UpdatedAt: time.Now(),
	}

	// Get all metric categories
	systemMetrics, _ := c.GetSystemMetrics(ctx)
	dashboard.System = systemMetrics

	consensusMetrics, _ := c.GetConsensusMetrics(ctx)
	dashboard.Consensus = consensusMetrics

	storageMetrics, _ := c.GetStorageMetrics(ctx)
	dashboard.Storage = storageMetrics

	rewardMetrics, _ := c.GetRewardMetrics(ctx)
	dashboard.Rewards = rewardMetrics

	networkMetrics, _ := c.GetNetworkMetrics(ctx)
	dashboard.Network = networkMetrics

	inferenceMetrics, _ := c.GetInferenceMetrics(ctx)
	dashboard.Inference = inferenceMetrics

	patternMetrics, _ := c.GetPatternMetrics(ctx)
	dashboard.Patterns = patternMetrics

	// Get top nodes by reputation
	topNodes, _ := c.getTopNodes(ctx, 10)
	dashboard.TopNodes = topNodes

	return dashboard, nil
}

// GetConsensusMetrics retrieves consensus metrics
func (c *Collector) GetConsensusMetrics(ctx context.Context) (*ConsensusMetrics, error) {
	metrics := &ConsensusMetrics{}

	totalRounds, _ := c.countRows("consensus_validations", "", "", nil)
	metrics.TotalRounds = int64(totalRounds)

	completedRounds, _ := c.countRows("consensus_validations", "validation_result = {:result}", "",
		map[string]interface{}{"result": "approved"})
	metrics.CompletedRounds = int64(completedRounds)

	failedRounds, _ := c.countRows("consensus_validations", "validation_result = {:result}", "",
		map[string]interface{}{"result": "rejected"})
	metrics.FailedRounds = int64(failedRounds)

	// No code times a round, so this one reads the recorded metrics.
	avgRoundTime, _ := c.getMetricValue(ctx, "consensus_round_time", CategoryConsensus, AggregationAvg)
	metrics.AverageRoundTime = avgRoundTime

	// The consensus_round column holds how many votes the round carried, not a
	// round index, so averaging it gives the average votes per round.
	avgVotes, _ := c.avgFloatColumn("consensus_validations", "", "", nil, "consensus_round")
	metrics.AverageVotes = avgVotes

	if metrics.TotalRounds > 0 {
		metrics.ConsensusRate = (float64(metrics.CompletedRounds) / float64(metrics.TotalRounds)) * 100
	}

	byzantineDetections, _ := c.getMetricValue(ctx, "byzantine_detections", CategoryConsensus, AggregationSum)
	metrics.ByzantineDetections = int64(byzantineDetections)

	return metrics, nil
}

// GetStorageMetrics retrieves storage metrics
func (c *Collector) GetStorageMetrics(ctx context.Context) (*StorageMetrics, error) {
	metrics := &StorageMetrics{
		ProviderStats: make(map[string]float64),
	}

	totalChunks, _ := c.countRows("storage_chunks", "", "", nil)
	metrics.TotalChunks = int64(totalChunks)

	totalSize, _ := c.sumFloatColumn("storage_chunks", "", "", nil, "size_bytes")
	metrics.TotalSize = int64(totalSize)

	if metrics.TotalChunks > 0 {
		metrics.AverageChunkSize = float64(metrics.TotalSize) / float64(metrics.TotalChunks)
	}

	replicationFactor, _ := c.avgFloatColumn("storage_chunks", "", "", nil, "redundancy_factor")
	metrics.ReplicationFactor = replicationFactor

	// No code counts a failed upload or a failed download, so these two read the
	// recorded metrics.
	failedUploads, _ := c.getMetricValue(ctx, "storage_uploads_failed", CategoryStorage, AggregationSum)
	metrics.FailedUploads = int64(failedUploads)

	failedDownloads, _ := c.getMetricValue(ctx, "storage_downloads_failed", CategoryStorage, AggregationSum)
	metrics.FailedDownloads = int64(failedDownloads)

	return metrics, nil
}

// GetRewardMetrics retrieves reward metrics
func (c *Collector) GetRewardMetrics(ctx context.Context) (*RewardMetrics, error) {
	metrics := &RewardMetrics{
		RewardsByType: make(map[string]float64),
	}

	// Every reward row the calculator wrote, and the subset the distributor
	// confirmed. Both in AEV, because the stored rows hold base units.
	totalIssued, _ := c.sumBaseUnitsColumn("reward_distributions", "", "", nil, "amount")
	metrics.TotalRewardsIssued = totalIssued

	totalDistributed, _ := c.sumBaseUnitsColumn("reward_distributions", "distributed_at != ''", "", nil, "amount")
	metrics.TotalRewardsDistributed = totalDistributed

	metrics.PendingRewards = totalIssued - totalDistributed

	distributedCount, _ := c.countRows("reward_distributions", "distributed_at != ''", "", nil)
	if totalDistributed > 0 && distributedCount > 0 {
		metrics.AverageRewardAmount = totalDistributed / float64(distributedCount)
	}

	// The same set of open stakes getStakeCount counts.
	totalStaked, _ := c.sumBaseUnitsColumn("stakes", "unstaked_at = ''", "", nil, "amount")
	metrics.TotalStaked = totalStaked

	totalSlashed, _ := c.sumBaseUnitsColumn("stakes", "slashed = true", "", nil, "slash_amount")
	metrics.TotalSlashed = totalSlashed

	transactionCount, _ := c.countRows("transactions", "", "", nil)
	metrics.TransactionCount = int64(transactionCount)

	return metrics, nil
}

// GetNetworkMetrics retrieves network metrics
func (c *Collector) GetNetworkMetrics(ctx context.Context) (*NetworkMetrics, error) {
	metrics := &NetworkMetrics{
		NodesByType: make(map[string]int),
	}

	totalNodes, _ := c.getNodeCount(ctx, "")
	metrics.TotalNodes = totalNodes

	onlineNodes, _ := c.getNodeCount(ctx, "online")
	metrics.OnlineNodes = onlineNodes

	offlineNodes, _ := c.getNodeCount(ctx, "offline")
	metrics.OfflineNodes = offlineNodes

	suspendedNodes, _ := c.getNodeCount(ctx, "suspended")
	metrics.SuspendedNodes = suspendedNodes

	avgReputation, _ := c.avgFloatColumn("neurosymbolic_nodes", "", "", nil, "reputation_score")
	metrics.AverageReputation = avgReputation

	if metrics.TotalNodes > 0 {
		metrics.NetworkHealth = (float64(metrics.OnlineNodes) / float64(metrics.TotalNodes)) * 100
	}

	messagesSent, _ := c.getMetricValue(ctx, "network_messages_sent", CategoryNetwork, AggregationSum)
	metrics.MessagesSent = int64(messagesSent)

	messagesReceived, _ := c.getMetricValue(ctx, "network_messages_received", CategoryNetwork, AggregationSum)
	metrics.MessagesReceived = int64(messagesReceived)

	avgLatency, _ := c.getMetricValue(ctx, "network_latency", CategoryNetwork, AggregationAvg)
	metrics.AverageLatency = avgLatency

	return metrics, nil
}

// GetInferenceMetrics retrieves inference metrics
func (c *Collector) GetInferenceMetrics(ctx context.Context) (*InferenceMetrics, error) {
	metrics := &InferenceMetrics{}

	totalSessions, _ := c.countRows("inference_sessions", "", "", nil)
	metrics.TotalSessions = int64(totalSessions)

	// inference_sessions carries no status column, so completion and failure are
	// not recorded. The subtraction that used to follow them is removed rather
	// than kept at zero: with a real session count it would report every session
	// as failed.
	completedSessions, _ := c.getMetricValue(ctx, "inference_sessions_completed", CategoryInference, AggregationSum)
	metrics.CompletedSessions = int64(completedSessions)

	avgLatency, _ := c.avgFloatColumn("inference_sessions", "", "", nil, "execution_time_ms")
	metrics.AverageLatency = avgLatency

	avgConfidence, _ := c.avgFloatColumn("inference_sessions", "", "", nil, "confidence_score")
	metrics.AverageConfidence = avgConfidence

	// No column stores a token count or a model set, so these two read the
	// recorded metrics.
	totalTokens, _ := c.getMetricValue(ctx, "inference_tokens", CategoryInference, AggregationSum)
	metrics.TotalTokensProcessed = int64(totalTokens)

	modelsUsed, _ := c.getMetricValue(ctx, "inference_models", CategoryInference, AggregationCount)
	metrics.ModelsUsed = int(modelsUsed)

	return metrics, nil
}

// GetPatternMetrics retrieves pattern metrics
func (c *Collector) GetPatternMetrics(ctx context.Context) (*PatternMetrics, error) {
	metrics := &PatternMetrics{
		PatternsByCategory: make(map[string]int64),
	}

	totalPatterns, _ := c.countRows("patterns", "", "", nil)
	metrics.TotalPatterns = int64(totalPatterns)

	avgQuality, _ := c.avgFloatColumn("patterns", "", "", nil, "quality_score")
	metrics.AverageQuality = avgQuality

	// The pattern collection holds no validated, rejected or compression-size
	// column, so these three read the recorded metrics and stay 0 until something
	// records them.
	validatedPatterns, _ := c.getMetricValue(ctx, "patterns_validated", CategoryPattern, AggregationSum)
	metrics.ValidatedPatterns = int64(validatedPatterns)

	rejectedPatterns, _ := c.getMetricValue(ctx, "patterns_rejected", CategoryPattern, AggregationSum)
	metrics.RejectedPatterns = int64(rejectedPatterns)

	compressionRatio, _ := c.getMetricValue(ctx, "pattern_compression_ratio", CategoryPattern, AggregationAvg)
	metrics.CompressionRatio = compressionRatio

	return metrics, nil
}

// Helper methods

func (c *Collector) storeMetric(ctx context.Context, metric *Metric) error {
	collection, err := c.app.Dao().FindCollectionByNameOrId("system_analytics")
	if err != nil {
		// Collection might not exist yet, skip silently
		return nil
	}

	record := models.NewRecord(collection)

	record.Set("metric_id", metric.ID)
	record.Set("name", metric.Name)
	record.Set("type", string(metric.Type))
	record.Set("category", string(metric.Category))
	record.Set("value", metric.Value)
	record.Set("unit", metric.Unit)

	labelsJSON, _ := json.Marshal(metric.Labels)
	record.Set("labels", string(labelsJSON))

	metadataJSON, _ := json.Marshal(metric.Metadata)
	record.Set("metadata", string(metadataJSON))

	record.Set("timestamp", metric.Timestamp)

	return c.app.Dao().SaveRecord(record)
}

func (c *Collector) generateMetricID(metric *Metric) string {
	data := fmt.Sprintf("%s:%s:%s:%d", metric.Name, metric.Category, metric.Type, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "metric_" + hex.EncodeToString(hash[:])[:16]
}

// maxReadRows bounds one collection read. Both system_analytics, which only
// POST /analytics/record writes, and the state collections are read whole, so a
// read that needs more rows than this is a bound to record rather than a case
// the running node reaches.
const maxReadRows = 10000

// readRows reads the rows of one collection matching a filter and a sort. An
// empty filter is replaced with one that holds for every row, because the DAO
// refuses an empty filter expression.
func (c *Collector) readRows(collection, filter, sort string, params map[string]interface{}) ([]*models.Record, error) {
	if filter == "" {
		filter = "id != ''"
	}

	records, err := c.app.Dao().FindRecordsByFilter(collection, filter, sort, maxReadRows, 0, params)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", collection, err)
	}

	return records, nil
}

// countRows counts the rows of one collection matching a filter.
func (c *Collector) countRows(collection, filter, sort string, params map[string]interface{}) (int, error) {
	records, err := c.readRows(collection, filter, sort, params)
	if err != nil {
		return 0, err
	}

	return len(records), nil
}

// sumFloatColumn sums a numeric column over the matching rows.
func (c *Collector) sumFloatColumn(collection, filter, sort string, params map[string]interface{}, column string) (float64, error) {
	records, err := c.readRows(collection, filter, sort, params)
	if err != nil {
		return 0, err
	}

	total := 0.0
	for _, record := range records {
		total += record.GetFloat(column)
	}

	return total, nil
}

// avgFloatColumn averages a numeric column over the matching rows, and reads 0
// when no row matches.
func (c *Collector) avgFloatColumn(collection, filter, sort string, params map[string]interface{}, column string) (float64, error) {
	records, err := c.readRows(collection, filter, sort, params)
	if err != nil {
		return 0, err
	}

	if len(records) == 0 {
		return 0, nil
	}

	total := 0.0
	for _, record := range records {
		total += record.GetFloat(column)
	}

	return total / float64(len(records)), nil
}

// sumBaseUnitsColumn sums a column the money runtime stores in base units and
// returns the result in AEV, because the analytics types carry AEV while the
// stored rows hold base units.
func (c *Collector) sumBaseUnitsColumn(collection, filter, sort string, params map[string]interface{}, column string) (float64, error) {
	records, err := c.readRows(collection, filter, sort, params)
	if err != nil {
		return 0, err
	}

	total := int64(0)
	for _, record := range records {
		value, err := rewards.RecordInt64(record, column)
		if err != nil {
			return 0, err
		}
		total += value
	}

	return float64(total) / float64(rewards.BaseUnitsPerAEV), nil
}

// getMetricRecords reads the stored rows for one metric name and category,
// optionally restricted to rows at or after since.
func (c *Collector) getMetricRecords(ctx context.Context, name string, category MetricCategory, since time.Time) ([]*models.Record, error) {
	filter := "name = {:name} && category = {:category}"
	params := map[string]interface{}{
		"name":     name,
		"category": string(category),
	}

	if !since.IsZero() {
		filter += " && timestamp >= {:since}"
		// The timestamp column holds PocketBase's date layout in UTC, and the
		// filter compares it as text, so an RFC3339 param matches no row.
		params["since"] = since.UTC().Format(types.DefaultDateLayout)
	}

	return c.readRows("system_analytics", filter, "", params)
}

// metricValues extracts the stored value of each row.
func metricValues(records []*models.Record) []float64 {
	values := make([]float64, len(records))
	for i, record := range records {
		values[i] = record.GetFloat("value")
	}
	return values
}

func (c *Collector) getMetricValue(ctx context.Context, name string, category MetricCategory, agg AggregationFunc) (float64, error) {
	records, err := c.getMetricRecords(ctx, name, category, time.Time{})
	if err != nil {
		return 0, err
	}

	return applyAggregation(metricValues(records), agg)
}

func (c *Collector) getMetricValueWithLabel(ctx context.Context, name string, category MetricCategory, labelKey, labelValue string, agg AggregationFunc) (float64, error) {
	records, err := c.getMetricRecords(ctx, name, category, time.Time{})
	if err != nil {
		return 0, err
	}

	matched := make([]*models.Record, 0, len(records))
	for _, record := range records {
		if labelMatches(record, labelKey, labelValue) {
			matched = append(matched, record)
		}
	}

	return applyAggregation(metricValues(matched), agg)
}

// labelMatches reports whether a row's labels map holds the key with the value.
// The labels column reads back as types.JsonRaw, and a row recorded without
// labels holds "null", which unmarshals to a nil map and matches nothing.
func labelMatches(record *models.Record, key, value string) bool {
	raw, ok := record.Get("labels").(types.JsonRaw)
	if !ok || len(raw) == 0 {
		return false
	}

	var labels map[string]string
	if err := json.Unmarshal(raw, &labels); err != nil {
		return false
	}

	got, ok := labels[key]
	return ok && got == value
}

// getRecentRate returns the sum of a metric over the trailing window divided by
// the window in seconds.
func (c *Collector) getRecentRate(ctx context.Context, name string, category MetricCategory, seconds int) (float64, error) {
	if seconds <= 0 {
		return 0, fmt.Errorf("rate window must be positive, got %d seconds", seconds)
	}

	records, err := c.getMetricRecords(ctx, name, category, time.Now().Add(-time.Duration(seconds)*time.Second))
	if err != nil {
		return 0, err
	}

	total, err := applyAggregation(metricValues(records), AggregationSum)
	if err != nil {
		return 0, err
	}

	return total / float64(seconds), nil
}

func (c *Collector) getNodeCount(ctx context.Context, status string) (int, error) {
	filter := ""
	params := map[string]interface{}{}

	if status != "" {
		filter = "status = {:status}"
		params["status"] = status
	}

	return c.countRows("neurosymbolic_nodes", filter, "", params)
}

func (c *Collector) getStakeCount(ctx context.Context, includeUnstaked bool) (int, error) {
	filter := "unstaked_at = ''"
	if includeUnstaked {
		filter = ""
	}

	return c.countRows("stakes", filter, "", nil)
}

// uptimeWindow is the trailing span system uptime is measured over. A chain
// younger than the window is measured from its first stored block instead, so a
// node deployed ten minutes ago does not publish ten minutes of missing slots.
const uptimeWindow = time.Hour

// calculateUptime measures the share of the trailing block slots the chain
// filled. One row in chain_blocks is written per appended block, and PocketBase
// stamps each row with created when it is inserted, so the rows in the window
// are the blocks produced in it and the slots they should have filled are the
// window divided by the block cadence. Both constants come from the chain's own
// configuration rather than being repeated here.
func (c *Collector) calculateUptime(ctx context.Context) (float64, error) {
	interval := chain.DefaultConfig().BlockInterval

	// The chain's first stored block bounds the window: a node deployed ten
	// minutes ago is measured from its first block rather than from an hour ago,
	// so it does not publish ten minutes of slots it never had. One row is read
	// for this, which is why the read is bounded here instead of going through
	// readRows.
	first, err := c.app.Dao().FindRecordsByFilter("chain_blocks", "height >= 0", "created", 1, 0, nil)
	if err != nil {
		return 0, fmt.Errorf("reading the first stored block: %w", err)
	}
	if len(first) == 0 {
		return 0, fmt.Errorf("no stored block to measure uptime from")
	}

	now := time.Now().UTC()
	windowStart := now.Add(-uptimeWindow)
	if stored := first[0].GetDateTime("created").Time().UTC(); stored.After(windowStart) {
		windowStart = stored
	}

	span := now.Sub(windowStart)
	expected := int(span / interval)
	if expected < 1 {
		// Fewer than one whole interval has elapsed since the first stored
		// block, so no slot has come due yet.
		return 100, nil
	}

	observed, err := c.countRows("chain_blocks", "created >= {:since}", "", map[string]interface{}{
		"since": windowStart.Format(types.DefaultDateLayout),
	})
	if err != nil {
		return 0, err
	}

	if observed >= expected {
		return 100, nil
	}

	return float64(observed) / float64(expected) * 100, nil
}

// calculateNodeUptime reads the node_uptime metric recorded for a node. No code
// in the node records one yet, so this reads 0 until something does; the
// constant it replaced published 98.0 for every node whatever its state. The
// package has no "last" aggregation, so several recorded rows read as their
// average.
func (c *Collector) calculateNodeUptime(ctx context.Context, nodeID string) (float64, error) {
	return c.getMetricValueWithLabel(ctx, "node_uptime", CategoryNode, "node_id", nodeID, AggregationAvg)
}

func (c *Collector) getTotalRewardsForNode(ctx context.Context, nodeID string) (float64, error) {
	return c.sumBaseUnitsColumn(
		"reward_distributions",
		"node_id = {:nodeID} && distributed_at != ''",
		"",
		map[string]interface{}{"nodeID": nodeID},
		"amount",
	)
}

func (c *Collector) getTopNodes(ctx context.Context, limit int) ([]*NodeMetrics, error) {
	records, err := c.readRows("neurosymbolic_nodes", "", "-reputation_score", nil)
	if err != nil {
		return nil, err
	}

	if limit > 0 && len(records) > limit {
		records = records[:limit]
	}

	nodes := make([]*NodeMetrics, 0, len(records))
	for _, record := range records {
		nodeMetrics, err := c.GetNodeMetrics(ctx, record.GetString("node_id"))
		if err == nil {
			nodes = append(nodes, nodeMetrics)
		}
	}

	return nodes, nil
}
