package analytics

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/tools/types"
)

// QueryEngine executes analytics queries
type QueryEngine struct {
	app       *pocketbase.PocketBase
	collector *Collector
}

// NewQueryEngine creates a new query engine
func NewQueryEngine(app *pocketbase.PocketBase, collector *Collector) *QueryEngine {
	return &QueryEngine{
		app:       app,
		collector: collector,
	}
}

// Execute executes an analytics query
func (qe *QueryEngine) Execute(ctx context.Context, req *QueryRequest) (*QueryResponse, error) {
	resp := &QueryResponse{
		Metric:     req.Metric,
		Category:   req.Category,
		ExecutedAt: time.Now(),
	}

	// If time series is requested
	if req.Interval != "" && req.StartTime != nil && req.EndTime != nil {
		timeSeries, err := qe.executeTimeSeriesQuery(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("time series query failed: %w", err)
		}
		resp.TimeSeries = timeSeries
		resp.Count = len(timeSeries.DataPoints)
		return resp, nil
	}

	// Execute single value query
	result, err := qe.executeSingleValueQuery(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	resp.Result = result
	resp.Count = 1

	return resp, nil
}

// executeTimeSeriesQuery executes a time-series query
func (qe *QueryEngine) executeTimeSeriesQuery(ctx context.Context, req *QueryRequest) (*TimeSeriesData, error) {
	timeSeries := &TimeSeriesData{
		Metric:     req.Metric,
		Category:   req.Category,
		StartTime:  *req.StartTime,
		EndTime:    *req.EndTime,
		Interval:   req.Interval,
		DataPoints: []TimeSeriesDataPoint{},
	}

	// Parse interval
	intervalDuration, err := parseInterval(req.Interval)
	if err != nil {
		return nil, err
	}

	// Generate time buckets
	buckets := qe.generateTimeBuckets(*req.StartTime, *req.EndTime, intervalDuration)

	// Query metrics for each bucket
	for _, bucketStart := range buckets {
		bucketEnd := bucketStart.Add(intervalDuration)

		value, err := qe.queryMetricForTimeRange(ctx, req.Metric, req.Category, bucketStart, bucketEnd, req.Aggregation, req.Filters)
		if err != nil {
			// A bucket whose read failed is returned rather than skipped: skipping it
			// published a series with a hole in it and no indication that the hole was
			// a failed read.
			return nil, fmt.Errorf("time series bucket %s: %w", bucketStart.Format(time.RFC3339), err)
		}

		timeSeries.DataPoints = append(timeSeries.DataPoints, TimeSeriesDataPoint{
			Timestamp: bucketStart,
			Value:     value,
			Labels:    req.Filters,
		})
	}

	return timeSeries, nil
}

// executeSingleValueQuery executes a single value query
func (qe *QueryEngine) executeSingleValueQuery(ctx context.Context, req *QueryRequest) (interface{}, error) {
	startTime := time.Now().Add(-24 * time.Hour) // Default last 24 hours
	endTime := time.Now()

	if req.StartTime != nil {
		startTime = *req.StartTime
	}
	if req.EndTime != nil {
		endTime = *req.EndTime
	}

	aggregation := req.Aggregation
	if aggregation == "" {
		aggregation = "avg"
	}

	value, err := qe.queryMetricForTimeRange(ctx, req.Metric, req.Category, startTime, endTime, aggregation, req.Filters)
	if err != nil {
		return nil, err
	}

	return value, nil
}

// queryMetricForTimeRange queries metrics for a specific time range
func (qe *QueryEngine) queryMetricForTimeRange(ctx context.Context, metric string, category MetricCategory, startTime, endTime time.Time, aggregation string, filters map[string]string) (float64, error) {
	// Build filter
	filter := "name = {:metric} && timestamp >= {:start} && timestamp <= {:end}"
	params := map[string]interface{}{
		"metric": metric,
		// The timestamp column holds PocketBase's date layout in UTC and the DAO
		// compares date columns as text, so an RFC3339 param matches no row and the
		// query reads 0 for every time range.
		"start": startTime.UTC().Format(types.DefaultDateLayout),
		"end":   endTime.UTC().Format(types.DefaultDateLayout),
	}

	if category != "" {
		filter += " && category = {:category}"
		params["category"] = string(category)
	}

	// Add label filters
	// Note: This would require JSONB query support or separate label columns
	// For now, simplified implementation

	records, err := qe.app.Dao().FindRecordsByFilter("system_analytics", filter, "", 10000, 0, params)
	if err != nil {
		return 0, fmt.Errorf("failed to query metrics: %w", err)
	}

	if len(records) == 0 {
		return 0, nil
	}

	// Extract values
	values := make([]float64, len(records))
	for i, record := range records {
		values[i] = record.GetFloat("value")
	}

	// Apply aggregation
	return applyAggregation(values, AggregationFunc(aggregation))
}

// generateTimeBuckets generates time buckets for the given range and interval
func (qe *QueryEngine) generateTimeBuckets(start, end time.Time, interval time.Duration) []time.Time {
	buckets := []time.Time{}

	current := start
	for current.Before(end) {
		buckets = append(buckets, current)
		current = current.Add(interval)
	}

	return buckets
}

// QueryNodePerformance queries performance metrics for a node over time
func (qe *QueryEngine) QueryNodePerformance(ctx context.Context, nodeID string, startTime, endTime time.Time, interval string) (map[string]*TimeSeriesData, error) {
	result := make(map[string]*TimeSeriesData)

	metrics := []string{
		"node_requests",
		"node_latency",
		"node_success_rate",
		"reputation_score",
	}

	for _, metric := range metrics {
		req := &QueryRequest{
			Metric:    metric,
			Category:  CategoryNode,
			StartTime: &startTime,
			EndTime:   &endTime,
			Interval:  interval,
			Filters: map[string]string{
				"node_id": nodeID,
			},
			Aggregation: "avg",
		}

		timeSeries, err := qe.executeTimeSeriesQuery(ctx, req)
		if err != nil {
			// A metric whose read failed is returned rather than dropped from the
			// map: dropping it published a trend set with no indication that a
			// series went unread.
			return nil, fmt.Errorf("query %s: %w", metric, err)
		}

		result[metric] = timeSeries
	}

	return result, nil
}

// QuerySystemTrends queries system-wide trends
func (qe *QueryEngine) QuerySystemTrends(ctx context.Context, startTime, endTime time.Time, interval string) (map[string]*TimeSeriesData, error) {
	result := make(map[string]*TimeSeriesData)

	metrics := []string{
		"requests_total",
		"request_latency",
		"active_nodes",
		"consensus_rounds",
		"rewards_distributed",
	}

	categories := map[string]MetricCategory{
		"requests_total":      CategorySystem,
		"request_latency":     CategorySystem,
		"active_nodes":        CategoryNetwork,
		"consensus_rounds":    CategoryConsensus,
		"rewards_distributed": CategoryReward,
	}

	for _, metric := range metrics {
		req := &QueryRequest{
			Metric:      metric,
			Category:    categories[metric],
			StartTime:   &startTime,
			EndTime:     &endTime,
			Interval:    interval,
			Aggregation: "avg",
		}

		timeSeries, err := qe.executeTimeSeriesQuery(ctx, req)
		if err != nil {
			// A metric whose read failed is returned rather than dropped from the
			// map: dropping it published a trend set with no indication that a
			// series went unread.
			return nil, fmt.Errorf("query %s: %w", metric, err)
		}

		result[metric] = timeSeries
	}

	return result, nil
}

// QueryTopPerformers queries top performing nodes
func (qe *QueryEngine) QueryTopPerformers(ctx context.Context, metric string, limit int, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	// This would aggregate metrics by node and return top performers
	// Simplified implementation
	topNodes, err := qe.collector.getTopNodes(ctx, limit)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(topNodes))
	for i, node := range topNodes {
		result[i] = map[string]interface{}{
			"node_id":          node.NodeID,
			"reputation_score": node.ReputationScore,
			"success_rate":     node.SuccessRate,
			"total_rewards":    node.TotalRewardsEarned,
			"uptime":           node.Uptime,
		}
	}

	return result, nil
}

// QueryComparison compares metrics across multiple entities
func (qe *QueryEngine) QueryComparison(ctx context.Context, metric string, category MetricCategory, entities []string, startTime, endTime time.Time) (map[string]float64, error) {
	result := make(map[string]float64)

	for _, entity := range entities {
		req := &QueryRequest{
			Metric:    metric,
			Category:  category,
			StartTime: &startTime,
			EndTime:   &endTime,
			Filters: map[string]string{
				"entity_id": entity,
			},
			Aggregation: "avg",
		}

		value, err := qe.executeSingleValueQuery(ctx, req)
		if err != nil {
			// An entity whose read failed is returned rather than left out of the
			// map: leaving it out published a comparison with a missing entity and
			// no indication that the read failed.
			return nil, fmt.Errorf("comparison %s: %w", entity, err)
		}

		if floatValue, ok := value.(float64); ok {
			result[entity] = floatValue
		}
	}

	return result, nil
}

// Helper functions

// parseInterval parses interval string to duration
func parseInterval(interval string) (time.Duration, error) {
	switch interval {
	case "1m":
		return 1 * time.Minute, nil
	case "5m":
		return 5 * time.Minute, nil
	case "15m":
		return 15 * time.Minute, nil
	case "30m":
		return 30 * time.Minute, nil
	case "1h":
		return 1 * time.Hour, nil
	case "6h":
		return 6 * time.Hour, nil
	case "12h":
		return 12 * time.Hour, nil
	case "1d":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid interval: %s", interval)
	}
}

// applyAggregation applies aggregation function to values
func applyAggregation(values []float64, agg AggregationFunc) (float64, error) {
	if len(values) == 0 {
		return 0, nil
	}

	switch agg {
	case AggregationAvg:
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		return sum / float64(len(values)), nil

	case AggregationSum:
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		return sum, nil

	case AggregationMin:
		min := values[0]
		for _, v := range values {
			if v < min {
				min = v
			}
		}
		return min, nil

	case AggregationMax:
		max := values[0]
		for _, v := range values {
			if v > max {
				max = v
			}
		}
		return max, nil

	case AggregationCount:
		return float64(len(values)), nil

	case AggregationP50:
		return percentile(values, 0.5), nil

	case AggregationP95:
		return percentile(values, 0.95), nil

	case AggregationP99:
		return percentile(values, 0.99), nil

	default:
		return 0, fmt.Errorf("unknown aggregation function: %s", agg)
	}
}

// percentile calculates percentile of sorted values
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}

	// Sort values
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	// Calculate percentile index
	index := int(float64(len(sorted)-1) * p)
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}

	return sorted[index]
}
