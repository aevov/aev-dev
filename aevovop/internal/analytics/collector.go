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

// GetSystemMetrics retrieves current system metrics. Every read it makes is
// checked: a read that fails is returned, because a caller cannot tell a
// measured zero from a zero published after a failed read. An unrecorded metric
// is not a failure and still reads 0.
func (c *Collector) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	metrics := &SystemMetrics{
		LastUpdated: time.Now(),
	}

	// No code in the node counts an API request or times one, so these five read
	// the recorded metrics and stay 0 until something records them.
	totalRequests, err := c.getMetricValue(ctx, "requests_total", CategorySystem, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("system metrics: requests_total: %w", err)
	}
	metrics.TotalRequests = int64(totalRequests)

	successRequests, err := c.getMetricValue(ctx, "requests_success", CategorySystem, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("system metrics: requests_success: %w", err)
	}
	metrics.SuccessfulRequests = int64(successRequests)

	metrics.FailedRequests = metrics.TotalRequests - metrics.SuccessfulRequests

	avgLatency, err := c.getMetricValue(ctx, "request_latency", CategorySystem, AggregationAvg)
	if err != nil {
		return nil, fmt.Errorf("system metrics: request_latency: %w", err)
	}
	metrics.AverageLatency = avgLatency

	rps, err := c.getRecentRate(ctx, "requests_total", CategorySystem, 60)
	if err != nil {
		return nil, fmt.Errorf("system metrics: requests per second: %w", err)
	}
	metrics.RequestsPerSecond = rps

	activeNodes, err := c.getNodeCount(ctx, "online")
	if err != nil {
		return nil, fmt.Errorf("system metrics: online node count: %w", err)
	}
	metrics.ActiveNodes = activeNodes

	// Bytes the chunk manager wrote. used_storage has no counterpart: the chunk
	// collection holds one row per chunk and no used-against-total split.
	totalStorage, err := c.sumFloatColumn("storage_chunks", "", "", nil, "size_bytes")
	if err != nil {
		return nil, fmt.Errorf("system metrics: total storage: %w", err)
	}
	metrics.TotalStorage = int64(totalStorage)

	usedStorage, err := c.getMetricValue(ctx, "storage_used", CategoryStorage, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("system metrics: storage_used: %w", err)
	}
	metrics.UsedStorage = int64(usedStorage)

	// Rewards the distributor confirmed, in AEV.
	totalRewards, err := c.sumBaseUnitsColumn("reward_distributions", "distributed_at != ''", "", nil, "amount")
	if err != nil {
		return nil, fmt.Errorf("system metrics: rewards issued: %w", err)
	}
	metrics.TotalRewardsIssued = totalRewards

	activeStakes, err := c.getStakeCount(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("system metrics: active stake count: %w", err)
	}
	metrics.ActiveStakes = activeStakes

	// One row per round the consensus engine recorded.
	consensusRounds, err := c.countRows("consensus_validations", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("system metrics: consensus rounds: %w", err)
	}
	metrics.ConsensusRoundsTotal = int64(consensusRounds)

	uptime, err := c.calculateUptime(ctx)
	if err != nil {
		return nil, fmt.Errorf("system metrics: uptime: %w", err)
	}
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
	requestCount, err := c.getMetricValueWithLabel(ctx, "node_requests", CategoryNode, "node_id", nodeID, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: node_requests: %w", nodeID, err)
	}
	metrics.RequestCount = int64(requestCount)

	// Calculate success rate
	successCount, err := c.getMetricValueWithLabel(ctx, "node_success", CategoryNode, "node_id", nodeID, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: node_success: %w", nodeID, err)
	}
	if metrics.RequestCount > 0 {
		metrics.SuccessRate = (successCount / float64(metrics.RequestCount)) * 100
	}

	// Average latency
	avgLatency, err := c.getMetricValueWithLabel(ctx, "node_latency", CategoryNode, "node_id", nodeID, AggregationAvg)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: node_latency: %w", nodeID, err)
	}
	metrics.AverageLatency = avgLatency

	// Total rewards
	totalRewards, err := c.getTotalRewardsForNode(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: rewards earned: %w", nodeID, err)
	}
	metrics.TotalRewardsEarned = totalRewards

	// Validations
	validations, err := c.getMetricValueWithLabel(ctx, "validations_completed", CategoryNode, "node_id", nodeID, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: validations_completed: %w", nodeID, err)
	}
	metrics.ValidationsCompleted = int64(validations)

	// Storage provided
	storageProvided, err := c.getMetricValueWithLabel(ctx, "storage_provided", CategoryNode, "node_id", nodeID, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: storage_provided: %w", nodeID, err)
	}
	metrics.StorageProvided = int64(storageProvided)

	// Inference executed
	inferenceCount, err := c.getMetricValueWithLabel(ctx, "inference_executed", CategoryNode, "node_id", nodeID, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: inference_executed: %w", nodeID, err)
	}
	metrics.InferenceExecuted = int64(inferenceCount)

	// Calculate uptime
	uptime, err := c.calculateNodeUptime(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("node metrics %s: node_uptime: %w", nodeID, err)
	}
	metrics.Uptime = uptime

	return metrics, nil
}

// GetDashboardData retrieves comprehensive dashboard data. One failed read fails
// the whole dashboard rather than publishing that section as zeros: the caller
// cannot tell a section that measured zero from one that failed to read.
func (c *Collector) GetDashboardData(ctx context.Context) (*DashboardData, error) {
	dashboard := &DashboardData{
		UpdatedAt: time.Now(),
	}

	// Get all metric categories
	systemMetrics, err := c.GetSystemMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: system: %w", err)
	}
	dashboard.System = systemMetrics

	consensusMetrics, err := c.GetConsensusMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: consensus: %w", err)
	}
	dashboard.Consensus = consensusMetrics

	storageMetrics, err := c.GetStorageMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: storage: %w", err)
	}
	dashboard.Storage = storageMetrics

	rewardMetrics, err := c.GetRewardMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: rewards: %w", err)
	}
	dashboard.Rewards = rewardMetrics

	networkMetrics, err := c.GetNetworkMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: network: %w", err)
	}
	dashboard.Network = networkMetrics

	inferenceMetrics, err := c.GetInferenceMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: inference: %w", err)
	}
	dashboard.Inference = inferenceMetrics

	patternMetrics, err := c.GetPatternMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("dashboard: patterns: %w", err)
	}
	dashboard.Patterns = patternMetrics

	// Get top nodes by reputation
	topNodes, err := c.getTopNodes(ctx, 10)
	if err != nil {
		return nil, fmt.Errorf("dashboard: top nodes: %w", err)
	}
	dashboard.TopNodes = topNodes

	return dashboard, nil
}

// GetConsensusMetrics retrieves consensus metrics
func (c *Collector) GetConsensusMetrics(ctx context.Context) (*ConsensusMetrics, error) {
	metrics := &ConsensusMetrics{}

	totalRounds, err := c.countRows("consensus_validations", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: total rounds: %w", err)
	}
	metrics.TotalRounds = int64(totalRounds)

	completedRounds, err := c.countRows("consensus_validations", "validation_result = {:result}", "",
		map[string]interface{}{"result": "approved"})
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: completed rounds: %w", err)
	}
	metrics.CompletedRounds = int64(completedRounds)

	failedRounds, err := c.countRows("consensus_validations", "validation_result = {:result}", "",
		map[string]interface{}{"result": "rejected"})
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: failed rounds: %w", err)
	}
	metrics.FailedRounds = int64(failedRounds)

	// No code times a round, so this one reads the recorded metrics.
	avgRoundTime, err := c.getMetricValue(ctx, "consensus_round_time", CategoryConsensus, AggregationAvg)
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: consensus_round_time: %w", err)
	}
	metrics.AverageRoundTime = avgRoundTime

	// The consensus_round column holds how many votes the round carried, not a
	// round index, so averaging it gives the average votes per round.
	avgVotes, err := c.avgFloatColumn("consensus_validations", "", "", nil, "consensus_round")
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: average votes: %w", err)
	}
	metrics.AverageVotes = avgVotes

	if metrics.TotalRounds > 0 {
		metrics.ConsensusRate = (float64(metrics.CompletedRounds) / float64(metrics.TotalRounds)) * 100
	}

	byzantineDetections, err := c.getMetricValue(ctx, "byzantine_detections", CategoryConsensus, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("consensus metrics: byzantine_detections: %w", err)
	}
	metrics.ByzantineDetections = int64(byzantineDetections)

	return metrics, nil
}

// GetStorageMetrics retrieves storage metrics
func (c *Collector) GetStorageMetrics(ctx context.Context) (*StorageMetrics, error) {
	metrics := &StorageMetrics{
		ProviderStats: make(map[string]float64),
	}

	totalChunks, err := c.countRows("storage_chunks", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("storage metrics: total chunks: %w", err)
	}
	metrics.TotalChunks = int64(totalChunks)

	totalSize, err := c.sumFloatColumn("storage_chunks", "", "", nil, "size_bytes")
	if err != nil {
		return nil, fmt.Errorf("storage metrics: total size: %w", err)
	}
	metrics.TotalSize = int64(totalSize)

	if metrics.TotalChunks > 0 {
		metrics.AverageChunkSize = float64(metrics.TotalSize) / float64(metrics.TotalChunks)
	}

	replicationFactor, err := c.avgFloatColumn("storage_chunks", "", "", nil, "redundancy_factor")
	if err != nil {
		return nil, fmt.Errorf("storage metrics: replication factor: %w", err)
	}
	metrics.ReplicationFactor = replicationFactor

	// No code counts a failed upload or a failed download, so these two read the
	// recorded metrics.
	failedUploads, err := c.getMetricValue(ctx, "storage_uploads_failed", CategoryStorage, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("storage metrics: storage_uploads_failed: %w", err)
	}
	metrics.FailedUploads = int64(failedUploads)

	failedDownloads, err := c.getMetricValue(ctx, "storage_downloads_failed", CategoryStorage, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("storage metrics: storage_downloads_failed: %w", err)
	}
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
	totalIssued, err := c.sumBaseUnitsColumn("reward_distributions", "", "", nil, "amount")
	if err != nil {
		return nil, fmt.Errorf("reward metrics: total issued: %w", err)
	}
	metrics.TotalRewardsIssued = totalIssued

	totalDistributed, err := c.sumBaseUnitsColumn("reward_distributions", "distributed_at != ''", "", nil, "amount")
	if err != nil {
		return nil, fmt.Errorf("reward metrics: total distributed: %w", err)
	}
	metrics.TotalRewardsDistributed = totalDistributed

	metrics.PendingRewards = totalIssued - totalDistributed

	distributedCount, err := c.countRows("reward_distributions", "distributed_at != ''", "", nil)
	if err != nil {
		return nil, fmt.Errorf("reward metrics: distributed count: %w", err)
	}
	if totalDistributed > 0 && distributedCount > 0 {
		metrics.AverageRewardAmount = totalDistributed / float64(distributedCount)
	}

	// The same set of open stakes getStakeCount counts.
	totalStaked, err := c.sumBaseUnitsColumn("stakes", "unstaked_at = ''", "", nil, "amount")
	if err != nil {
		return nil, fmt.Errorf("reward metrics: total staked: %w", err)
	}
	metrics.TotalStaked = totalStaked

	totalSlashed, err := c.sumBaseUnitsColumn("stakes", "slashed = true", "", nil, "slash_amount")
	if err != nil {
		return nil, fmt.Errorf("reward metrics: total slashed: %w", err)
	}
	metrics.TotalSlashed = totalSlashed

	transactionCount, err := c.countRows("transactions", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("reward metrics: transaction count: %w", err)
	}
	metrics.TransactionCount = int64(transactionCount)

	return metrics, nil
}

// GetNetworkMetrics retrieves network metrics
func (c *Collector) GetNetworkMetrics(ctx context.Context) (*NetworkMetrics, error) {
	metrics := &NetworkMetrics{
		NodesByType: make(map[string]int),
	}

	totalNodes, err := c.getNodeCount(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("network metrics: total nodes: %w", err)
	}
	metrics.TotalNodes = totalNodes

	onlineNodes, err := c.getNodeCount(ctx, "online")
	if err != nil {
		return nil, fmt.Errorf("network metrics: online nodes: %w", err)
	}
	metrics.OnlineNodes = onlineNodes

	offlineNodes, err := c.getNodeCount(ctx, "offline")
	if err != nil {
		return nil, fmt.Errorf("network metrics: offline nodes: %w", err)
	}
	metrics.OfflineNodes = offlineNodes

	suspendedNodes, err := c.getNodeCount(ctx, "suspended")
	if err != nil {
		return nil, fmt.Errorf("network metrics: suspended nodes: %w", err)
	}
	metrics.SuspendedNodes = suspendedNodes

	avgReputation, err := c.avgFloatColumn("neurosymbolic_nodes", "", "", nil, "reputation_score")
	if err != nil {
		return nil, fmt.Errorf("network metrics: average reputation: %w", err)
	}
	metrics.AverageReputation = avgReputation

	if metrics.TotalNodes > 0 {
		metrics.NetworkHealth = (float64(metrics.OnlineNodes) / float64(metrics.TotalNodes)) * 100
	}

	messagesSent, err := c.getMetricValue(ctx, "network_messages_sent", CategoryNetwork, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("network metrics: network_messages_sent: %w", err)
	}
	metrics.MessagesSent = int64(messagesSent)

	messagesReceived, err := c.getMetricValue(ctx, "network_messages_received", CategoryNetwork, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("network metrics: network_messages_received: %w", err)
	}
	metrics.MessagesReceived = int64(messagesReceived)

	avgLatency, err := c.getMetricValue(ctx, "network_latency", CategoryNetwork, AggregationAvg)
	if err != nil {
		return nil, fmt.Errorf("network metrics: network_latency: %w", err)
	}
	metrics.AverageLatency = avgLatency

	return metrics, nil
}

// GetInferenceMetrics retrieves inference metrics
func (c *Collector) GetInferenceMetrics(ctx context.Context) (*InferenceMetrics, error) {
	metrics := &InferenceMetrics{}

	totalSessions, err := c.countRows("inference_sessions", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("inference metrics: total sessions: %w", err)
	}
	metrics.TotalSessions = int64(totalSessions)

	// inference_sessions carries no status column, so completion and failure are
	// not recorded. The subtraction that used to follow them is removed rather
	// than kept at zero: with a real session count it would report every session
	// as failed.
	completedSessions, err := c.getMetricValue(ctx, "inference_sessions_completed", CategoryInference, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("inference metrics: inference_sessions_completed: %w", err)
	}
	metrics.CompletedSessions = int64(completedSessions)

	avgLatency, err := c.avgFloatColumn("inference_sessions", "", "", nil, "execution_time_ms")
	if err != nil {
		return nil, fmt.Errorf("inference metrics: average latency: %w", err)
	}
	metrics.AverageLatency = avgLatency

	avgConfidence, err := c.avgFloatColumn("inference_sessions", "", "", nil, "confidence_score")
	if err != nil {
		return nil, fmt.Errorf("inference metrics: average confidence: %w", err)
	}
	metrics.AverageConfidence = avgConfidence

	// No column stores a token count or a model set, so these two read the
	// recorded metrics.
	totalTokens, err := c.getMetricValue(ctx, "inference_tokens", CategoryInference, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("inference metrics: inference_tokens: %w", err)
	}
	metrics.TotalTokensProcessed = int64(totalTokens)

	modelsUsed, err := c.getMetricValue(ctx, "inference_models", CategoryInference, AggregationCount)
	if err != nil {
		return nil, fmt.Errorf("inference metrics: inference_models: %w", err)
	}
	metrics.ModelsUsed = int(modelsUsed)

	return metrics, nil
}

// GetPatternMetrics retrieves pattern metrics
func (c *Collector) GetPatternMetrics(ctx context.Context) (*PatternMetrics, error) {
	metrics := &PatternMetrics{
		PatternsByCategory: make(map[string]int64),
	}

	totalPatterns, err := c.countRows("patterns", "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("pattern metrics: total patterns: %w", err)
	}
	metrics.TotalPatterns = int64(totalPatterns)

	avgQuality, err := c.avgFloatColumn("patterns", "", "", nil, "quality_score")
	if err != nil {
		return nil, fmt.Errorf("pattern metrics: average quality: %w", err)
	}
	metrics.AverageQuality = avgQuality

	// The pattern collection holds no validated, rejected or compression-size
	// column, so these three read the recorded metrics and stay 0 until something
	// records them.
	validatedPatterns, err := c.getMetricValue(ctx, "patterns_validated", CategoryPattern, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("pattern metrics: patterns_validated: %w", err)
	}
	metrics.ValidatedPatterns = int64(validatedPatterns)

	rejectedPatterns, err := c.getMetricValue(ctx, "patterns_rejected", CategoryPattern, AggregationSum)
	if err != nil {
		return nil, fmt.Errorf("pattern metrics: patterns_rejected: %w", err)
	}
	metrics.RejectedPatterns = int64(rejectedPatterns)

	compressionRatio, err := c.getMetricValue(ctx, "pattern_compression_ratio", CategoryPattern, AggregationAvg)
	if err != nil {
		return nil, fmt.Errorf("pattern metrics: pattern_compression_ratio: %w", err)
	}
	metrics.CompressionRatio = compressionRatio

	return metrics, nil
}

// Helper methods

func (c *Collector) storeMetric(ctx context.Context, metric *Metric) error {
	collection, err := c.app.Dao().FindCollectionByNameOrId("system_analytics")
	if err != nil {
		// The only caller is POST /analytics/record, which runs after the
		// migrations, so a missing collection is a failed write and not a window
		// to skip: returning nil here reported success for a metric that was not
		// stored.
		return fmt.Errorf("storing metric: system_analytics: %w", err)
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
		// No stored block means no slot has been filled, so the measured share is
		// 0 rather than a refusal: a node that has not produced a block yet still
		// has to be answerable on /analytics/metrics, and the getters now return a
		// failed read instead of a zero, so a refusal here would turn that endpoint
		// into an error for every fresh node.
		return 0, nil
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
		if err != nil {
			// A registry row whose metrics cannot be read is a failed read, not a
			// node to drop from the list: dropping it published a shorter top list
			// with no indication that a row went unread.
			return nil, fmt.Errorf("top nodes: %w", err)
		}
		nodes = append(nodes, nodeMetrics)
	}

	return nodes, nil
}
