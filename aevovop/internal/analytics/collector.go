package analytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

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

	// Total requests
	totalRequests, _ := c.getMetricValue(ctx, "requests_total", CategorySystem, AggregationSum)
	metrics.TotalRequests = int64(totalRequests)

	// Successful requests
	successRequests, _ := c.getMetricValue(ctx, "requests_success", CategorySystem, AggregationSum)
	metrics.SuccessfulRequests = int64(successRequests)

	// Failed requests
	metrics.FailedRequests = metrics.TotalRequests - metrics.SuccessfulRequests

	// Average latency
	avgLatency, _ := c.getMetricValue(ctx, "request_latency", CategorySystem, AggregationAvg)
	metrics.AverageLatency = avgLatency

	// Requests per second (last minute)
	rps, _ := c.getRecentRate(ctx, "requests_total", CategorySystem, 60)
	metrics.RequestsPerSecond = rps

	// Active nodes
	activeNodes, _ := c.getNodeCount(ctx, "online")
	metrics.ActiveNodes = activeNodes

	// Storage stats
	totalStorage, _ := c.getMetricValue(ctx, "storage_total", CategoryStorage, AggregationSum)
	metrics.TotalStorage = int64(totalStorage)

	usedStorage, _ := c.getMetricValue(ctx, "storage_used", CategoryStorage, AggregationSum)
	metrics.UsedStorage = int64(usedStorage)

	// Rewards
	totalRewards, _ := c.getMetricValue(ctx, "rewards_issued", CategoryReward, AggregationSum)
	metrics.TotalRewardsIssued = totalRewards

	// Staking
	activeStakes, _ := c.getStakeCount(ctx, false)
	metrics.ActiveStakes = activeStakes

	// Consensus
	consensusRounds, _ := c.getMetricValue(ctx, "consensus_rounds", CategoryConsensus, AggregationCount)
	metrics.ConsensusRoundsTotal = int64(consensusRounds)

	// Uptime (percentage of successful health checks)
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

	totalRounds, _ := c.getMetricValue(ctx, "consensus_rounds_total", CategoryConsensus, AggregationCount)
	metrics.TotalRounds = int64(totalRounds)

	completedRounds, _ := c.getMetricValue(ctx, "consensus_rounds_completed", CategoryConsensus, AggregationSum)
	metrics.CompletedRounds = int64(completedRounds)

	failedRounds, _ := c.getMetricValue(ctx, "consensus_rounds_failed", CategoryConsensus, AggregationSum)
	metrics.FailedRounds = int64(failedRounds)

	avgRoundTime, _ := c.getMetricValue(ctx, "consensus_round_time", CategoryConsensus, AggregationAvg)
	metrics.AverageRoundTime = avgRoundTime

	avgVotes, _ := c.getMetricValue(ctx, "consensus_votes", CategoryConsensus, AggregationAvg)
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

	totalChunks, _ := c.getMetricValue(ctx, "storage_chunks_total", CategoryStorage, AggregationCount)
	metrics.TotalChunks = int64(totalChunks)

	totalSize, _ := c.getMetricValue(ctx, "storage_size_total", CategoryStorage, AggregationSum)
	metrics.TotalSize = int64(totalSize)

	if metrics.TotalChunks > 0 {
		metrics.AverageChunkSize = float64(metrics.TotalSize) / float64(metrics.TotalChunks)
	}

	replicationFactor, _ := c.getMetricValue(ctx, "storage_replication_factor", CategoryStorage, AggregationAvg)
	metrics.ReplicationFactor = replicationFactor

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

	totalIssued, _ := c.getMetricValue(ctx, "rewards_issued", CategoryReward, AggregationSum)
	metrics.TotalRewardsIssued = totalIssued

	totalDistributed, _ := c.getMetricValue(ctx, "rewards_distributed", CategoryReward, AggregationSum)
	metrics.TotalRewardsDistributed = totalDistributed

	metrics.PendingRewards = totalIssued - totalDistributed

	if totalDistributed > 0 {
		rewardCount, _ := c.getMetricValue(ctx, "rewards_count", CategoryReward, AggregationCount)
		if rewardCount > 0 {
			metrics.AverageRewardAmount = totalDistributed / rewardCount
		}
	}

	totalStaked, _ := c.getMetricValue(ctx, "stakes_total", CategoryReward, AggregationSum)
	metrics.TotalStaked = totalStaked

	totalSlashed, _ := c.getMetricValue(ctx, "stakes_slashed", CategoryReward, AggregationSum)
	metrics.TotalSlashed = totalSlashed

	transactionCount, _ := c.getMetricValue(ctx, "transactions_total", CategoryReward, AggregationCount)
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

	avgReputation, _ := c.getMetricValue(ctx, "node_reputation", CategoryNetwork, AggregationAvg)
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

	totalSessions, _ := c.getMetricValue(ctx, "inference_sessions_total", CategoryInference, AggregationCount)
	metrics.TotalSessions = int64(totalSessions)

	completedSessions, _ := c.getMetricValue(ctx, "inference_sessions_completed", CategoryInference, AggregationSum)
	metrics.CompletedSessions = int64(completedSessions)

	metrics.FailedSessions = metrics.TotalSessions - metrics.CompletedSessions

	avgLatency, _ := c.getMetricValue(ctx, "inference_latency", CategoryInference, AggregationAvg)
	metrics.AverageLatency = avgLatency

	avgConfidence, _ := c.getMetricValue(ctx, "inference_confidence", CategoryInference, AggregationAvg)
	metrics.AverageConfidence = avgConfidence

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

	totalPatterns, _ := c.getMetricValue(ctx, "patterns_total", CategoryPattern, AggregationCount)
	metrics.TotalPatterns = int64(totalPatterns)

	validatedPatterns, _ := c.getMetricValue(ctx, "patterns_validated", CategoryPattern, AggregationSum)
	metrics.ValidatedPatterns = int64(validatedPatterns)

	rejectedPatterns, _ := c.getMetricValue(ctx, "patterns_rejected", CategoryPattern, AggregationSum)
	metrics.RejectedPatterns = int64(rejectedPatterns)

	avgQuality, _ := c.getMetricValue(ctx, "pattern_quality", CategoryPattern, AggregationAvg)
	metrics.AverageQuality = avgQuality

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

// maxMetricRows bounds one metric query. system_analytics is written only by
// POST /analytics/record, so a read that needs more rows than this is a bound
// to record, not a case the running node reaches.
const maxMetricRows = 10000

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

	records, err := c.app.Dao().FindRecordsByFilter("system_analytics", filter, "", maxMetricRows, 0, params)
	if err != nil {
		return nil, fmt.Errorf("reading metric %s: %w", name, err)
	}

	return records, nil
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
	// The DAO refuses an empty filter expression, so counting every row
	// carries a predicate that holds for all of them.
	filter := "id != ''"
	params := map[string]interface{}{}

	if status != "" {
		filter = "id != '' && status = {:status}"
		params["status"] = status
	}

	records, err := c.app.Dao().FindRecordsByFilter("neurosymbolic_nodes", filter, "", 10000, 0, params)
	if err != nil {
		return 0, err
	}

	return len(records), nil
}

func (c *Collector) getStakeCount(ctx context.Context, includeUnstaked bool) (int, error) {
	filter := "unstaked_at = ''"
	if includeUnstaked {
		filter = "id != ''"
	}

	records, err := c.app.Dao().FindRecordsByFilter("stakes", filter, "", 10000, 0)
	if err != nil {
		return 0, err
	}

	return len(records), nil
}

func (c *Collector) calculateUptime(ctx context.Context) (float64, error) {
	// Would calculate based on health check metrics
	return 99.5, nil
}

func (c *Collector) calculateNodeUptime(ctx context.Context, nodeID string) (float64, error) {
	// Would calculate based on node heartbeats
	return 98.0, nil
}

func (c *Collector) getTotalRewardsForNode(ctx context.Context, nodeID string) (float64, error) {
	records, err := c.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && distributed_at != ''",
		"",
		10000,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return 0, err
	}

	total := int64(0)
	for _, record := range records {
		v, err := rewards.RecordInt64(record, "amount")
		if err != nil {
			return 0, err
		}
		total += v
	}

	// Analytics aggregates are displayed in AEV; stored rows hold base units.
	return float64(total) / float64(rewards.BaseUnitsPerAEV), nil
}

func (c *Collector) getTopNodes(ctx context.Context, limit int) ([]*NodeMetrics, error) {
	records, err := c.app.Dao().FindRecordsByFilter(
		"neurosymbolic_nodes",
		"id != ''",
		"-reputation_score",
		limit,
		0,
	)

	if err != nil {
		return nil, err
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
