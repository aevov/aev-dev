package analytics

import (
	"time"
)

// MetricType represents different types of metrics
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// MetricCategory represents metric categories
type MetricCategory string

const (
	CategorySystem    MetricCategory = "system"
	CategoryNode      MetricCategory = "node"
	CategoryConsensus MetricCategory = "consensus"
	CategoryStorage   MetricCategory = "storage"
	CategoryReward    MetricCategory = "reward"
	CategoryNetwork   MetricCategory = "network"
	CategoryInference MetricCategory = "inference"
	CategoryPattern   MetricCategory = "pattern"
)

// Metric represents a single metric data point
type Metric struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Type      MetricType             `json:"type"`
	Category  MetricCategory         `json:"category"`
	Value     float64                `json:"value"`
	Unit      string                 `json:"unit"`
	Labels    map[string]string      `json:"labels"`
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
}

// SystemMetrics represents overall system metrics
type SystemMetrics struct {
	TotalRequests        int64     `json:"total_requests"`
	SuccessfulRequests   int64     `json:"successful_requests"`
	FailedRequests       int64     `json:"failed_requests"`
	AverageLatency       float64   `json:"average_latency"` // milliseconds
	RequestsPerSecond    float64   `json:"requests_per_second"`
	Uptime               float64   `json:"uptime"` // percentage
	ActiveNodes          int       `json:"active_nodes"`
	TotalStorage         int64     `json:"total_storage"` // bytes
	UsedStorage          int64     `json:"used_storage"`  // bytes
	TotalRewardsIssued   float64   `json:"total_rewards_issued"`
	ActiveStakes         int       `json:"active_stakes"`
	ConsensusRoundsTotal int64     `json:"consensus_rounds_total"`
	LastUpdated          time.Time `json:"last_updated"`
}

// NodeMetrics represents metrics for a specific node
type NodeMetrics struct {
	NodeID               string    `json:"node_id"`
	RequestCount         int64     `json:"request_count"`
	SuccessRate          float64   `json:"success_rate"` // percentage
	AverageLatency       float64   `json:"average_latency"`
	Uptime               float64   `json:"uptime"`
	ReputationScore      float64   `json:"reputation_score"`
	TotalRewardsEarned   float64   `json:"total_rewards_earned"`
	ValidationsCompleted int64     `json:"validations_completed"`
	StorageProvided      int64     `json:"storage_provided"` // bytes
	InferenceExecuted    int64     `json:"inference_executed"`
	LastSeen             time.Time `json:"last_seen"`
}

// ConsensusMetrics represents consensus-related metrics
type ConsensusMetrics struct {
	TotalRounds         int64     `json:"total_rounds"`
	CompletedRounds     int64     `json:"completed_rounds"`
	FailedRounds        int64     `json:"failed_rounds"`
	AverageRoundTime    float64   `json:"average_round_time"` // seconds
	AverageVotes        float64   `json:"average_votes"`
	ConsensusRate       float64   `json:"consensus_rate"` // percentage
	ByzantineDetections int64     `json:"byzantine_detections"`
	LastRoundTime       time.Time `json:"last_round_time"`
}

// StorageMetrics represents storage-related metrics
type StorageMetrics struct {
	TotalChunks       int64              `json:"total_chunks"`
	TotalSize         int64              `json:"total_size"` // bytes
	ProviderStats     map[string]float64 `json:"provider_stats"`
	AverageChunkSize  float64            `json:"average_chunk_size"` // bytes
	ReplicationFactor float64            `json:"replication_factor"`
	FailedUploads     int64              `json:"failed_uploads"`
	FailedDownloads   int64              `json:"failed_downloads"`
	LastSyncTime      time.Time          `json:"last_sync_time"`
}

// RewardMetrics represents reward-related metrics
type RewardMetrics struct {
	TotalRewardsIssued    float64            `json:"total_rewards_issued"`
	TotalRewardsDistributed float64          `json:"total_rewards_distributed"`
	PendingRewards        float64            `json:"pending_rewards"`
	AverageRewardAmount   float64            `json:"average_reward_amount"`
	RewardsByType         map[string]float64 `json:"rewards_by_type"`
	TotalStaked           float64            `json:"total_staked"`
	TotalSlashed          float64            `json:"total_slashed"`
	TransactionCount      int64              `json:"transaction_count"`
	LastDistributionTime  time.Time          `json:"last_distribution_time"`
}

// NetworkMetrics represents network-related metrics
type NetworkMetrics struct {
	TotalNodes       int                `json:"total_nodes"`
	OnlineNodes      int                `json:"online_nodes"`
	OfflineNodes     int                `json:"offline_nodes"`
	SuspendedNodes   int                `json:"suspended_nodes"`
	AverageReputation float64           `json:"average_reputation"`
	NetworkHealth    float64            `json:"network_health"` // percentage
	NodesByType      map[string]int     `json:"nodes_by_type"`
	MessagesSent     int64              `json:"messages_sent"`
	MessagesReceived int64              `json:"messages_received"`
	AverageLatency   float64            `json:"average_latency"`
}

// InferenceMetrics represents inference-related metrics
type InferenceMetrics struct {
	TotalSessions      int64     `json:"total_sessions"`
	CompletedSessions  int64     `json:"completed_sessions"`
	FailedSessions     int64     `json:"failed_sessions"`
	AverageLatency     float64   `json:"average_latency"` // milliseconds
	AverageConfidence  float64   `json:"average_confidence"`
	TotalTokensProcessed int64   `json:"total_tokens_processed"`
	ModelsUsed         int       `json:"models_used"`
	LastSessionTime    time.Time `json:"last_session_time"`
}

// PatternMetrics represents pattern-related metrics
type PatternMetrics struct {
	TotalPatterns      int64              `json:"total_patterns"`
	ValidatedPatterns  int64              `json:"validated_patterns"`
	RejectedPatterns   int64              `json:"rejected_patterns"`
	PatternsByCategory map[string]int64   `json:"patterns_by_category"`
	AverageQuality     float64            `json:"average_quality"`
	CompressionRatio   float64            `json:"compression_ratio"`
	LastExtractionTime time.Time          `json:"last_extraction_time"`
}

// TimeSeriesData represents time-series data points
type TimeSeriesData struct {
	Metric    string                   `json:"metric"`
	Category  MetricCategory           `json:"category"`
	DataPoints []TimeSeriesDataPoint   `json:"data_points"`
	Interval  string                   `json:"interval"` // 1m, 5m, 1h, 1d
	StartTime time.Time                `json:"start_time"`
	EndTime   time.Time                `json:"end_time"`
}

// TimeSeriesDataPoint represents a single data point in time series
type TimeSeriesDataPoint struct {
	Timestamp time.Time              `json:"timestamp"`
	Value     float64                `json:"value"`
	Labels    map[string]string      `json:"labels,omitempty"`
}

// DashboardData represents comprehensive dashboard data
type DashboardData struct {
	System    *SystemMetrics    `json:"system"`
	Consensus *ConsensusMetrics `json:"consensus"`
	Storage   *StorageMetrics   `json:"storage"`
	Rewards   *RewardMetrics    `json:"rewards"`
	Network   *NetworkMetrics   `json:"network"`
	Inference *InferenceMetrics `json:"inference"`
	Patterns  *PatternMetrics   `json:"patterns"`
	TopNodes  []*NodeMetrics    `json:"top_nodes"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// QueryRequest represents an analytics query request
type QueryRequest struct {
	Metric    string                 `json:"metric"`
	Category  MetricCategory         `json:"category,omitempty"`
	StartTime *time.Time             `json:"start_time,omitempty"`
	EndTime   *time.Time             `json:"end_time,omitempty"`
	Interval  string                 `json:"interval,omitempty"` // 1m, 5m, 1h, 1d
	Filters   map[string]string      `json:"filters,omitempty"`
	Aggregation string               `json:"aggregation,omitempty"` // avg, sum, min, max, count
	Limit     int                    `json:"limit,omitempty"`
}

// QueryResponse represents an analytics query response
type QueryResponse struct {
	Metric     string          `json:"metric"`
	Category   MetricCategory  `json:"category"`
	Result     interface{}     `json:"result"`
	TimeSeries *TimeSeriesData `json:"time_series,omitempty"`
	Count      int             `json:"count"`
	ExecutedAt time.Time       `json:"executed_at"`
}

// AggregationFunc represents aggregation function types
type AggregationFunc string

const (
	AggregationAvg   AggregationFunc = "avg"
	AggregationSum   AggregationFunc = "sum"
	AggregationMin   AggregationFunc = "min"
	AggregationMax   AggregationFunc = "max"
	AggregationCount AggregationFunc = "count"
	AggregationP50   AggregationFunc = "p50"
	AggregationP95   AggregationFunc = "p95"
	AggregationP99   AggregationFunc = "p99"
)

// Alert represents an analytics alert
type Alert struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Metric      string                 `json:"metric"`
	Condition   string                 `json:"condition"` // gt, lt, eq, gte, lte
	Threshold   float64                `json:"threshold"`
	Severity    string                 `json:"severity"` // info, warning, critical
	Triggered   bool                   `json:"triggered"`
	TriggeredAt *time.Time             `json:"triggered_at,omitempty"`
	Message     string                 `json:"message"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// MetricsCollectorConfig represents collector configuration
type MetricsCollectorConfig struct {
	CollectionInterval time.Duration `json:"collection_interval"`
	RetentionPeriod    time.Duration `json:"retention_period"`
	EnableAggregation  bool          `json:"enable_aggregation"`
	EnableAlerts       bool          `json:"enable_alerts"`
	MaxMetricsPerBatch int           `json:"max_metrics_per_batch"`
}
