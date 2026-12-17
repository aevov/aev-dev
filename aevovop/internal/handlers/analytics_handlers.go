package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/aevov/aevovop/internal/analytics"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// AnalyticsHandlers contains all analytics-related HTTP handlers
type AnalyticsHandlers struct {
	collector   *analytics.Collector
	queryEngine *analytics.QueryEngine
}

// NewAnalyticsHandlers creates new analytics handlers
func NewAnalyticsHandlers(app *pocketbase.PocketBase) *AnalyticsHandlers {
	config := analytics.DefaultCollectorConfig()
	collector := analytics.NewCollector(app, config)
	queryEngine := analytics.NewQueryEngine(app, collector)

	return &AnalyticsHandlers{
		collector:   collector,
		queryEngine: queryEngine,
	}
}

// GetMetrics retrieves current system metrics
func (h *AnalyticsHandlers) GetMetrics(c echo.Context) error {
	category := c.QueryParam("category")

	var result interface{}
	var err error

	switch category {
	case "system", "":
		result, err = h.collector.GetSystemMetrics(c.Request().Context())
	case "consensus":
		result, err = h.collector.GetConsensusMetrics(c.Request().Context())
	case "storage":
		result, err = h.collector.GetStorageMetrics(c.Request().Context())
	case "reward":
		result, err = h.collector.GetRewardMetrics(c.Request().Context())
	case "network":
		result, err = h.collector.GetNetworkMetrics(c.Request().Context())
	case "inference":
		result, err = h.collector.GetInferenceMetrics(c.Request().Context())
	case "pattern":
		result, err = h.collector.GetPatternMetrics(c.Request().Context())
	default:
		return apis.NewBadRequestError("Invalid category", nil)
	}

	if err != nil {
		return apis.NewBadRequestError("Failed to get metrics", err)
	}

	return c.JSON(http.StatusOK, result)
}

// GetDashboard retrieves comprehensive dashboard data
func (h *AnalyticsHandlers) GetDashboard(c echo.Context) error {
	dashboard, err := h.collector.GetDashboardData(c.Request().Context())
	if err != nil {
		return apis.NewBadRequestError("Failed to get dashboard data", err)
	}

	return c.JSON(http.StatusOK, dashboard)
}

// QueryMetrics executes a custom analytics query
func (h *AnalyticsHandlers) QueryMetrics(c echo.Context) error {
	var req analytics.QueryRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Validate required fields
	if req.Metric == "" {
		return apis.NewBadRequestError("Metric name is required", nil)
	}

	resp, err := h.queryEngine.Execute(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Query failed", err)
	}

	return c.JSON(http.StatusOK, resp)
}

// GetNodeMetrics retrieves metrics for a specific node
func (h *AnalyticsHandlers) GetNodeMetrics(c echo.Context) error {
	nodeID := c.PathParam("nodeID")

	metrics, err := h.collector.GetNodeMetrics(c.Request().Context(), nodeID)
	if err != nil {
		return apis.NewNotFoundError("Node metrics not found", err)
	}

	return c.JSON(http.StatusOK, metrics)
}

// GetNodePerformance retrieves performance trends for a node
func (h *AnalyticsHandlers) GetNodePerformance(c echo.Context) error {
	nodeID := c.PathParam("nodeID")

	// Parse time range
	startTime, endTime, interval := h.parseTimeRangeParams(c)

	performance, err := h.queryEngine.QueryNodePerformance(
		c.Request().Context(),
		nodeID,
		startTime,
		endTime,
		interval,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to query node performance", err)
	}

	return c.JSON(http.StatusOK, performance)
}

// GetSystemTrends retrieves system-wide trends
func (h *AnalyticsHandlers) GetSystemTrends(c echo.Context) error {
	// Parse time range
	startTime, endTime, interval := h.parseTimeRangeParams(c)

	trends, err := h.queryEngine.QuerySystemTrends(
		c.Request().Context(),
		startTime,
		endTime,
		interval,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to query system trends", err)
	}

	return c.JSON(http.StatusOK, trends)
}

// GetTopPerformers retrieves top performing nodes
func (h *AnalyticsHandlers) GetTopPerformers(c echo.Context) error {
	// Parse parameters
	metric := c.QueryParam("metric")
	if metric == "" {
		metric = "reputation_score"
	}

	limit := 10
	if l := c.QueryParam("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	startTime, endTime, _ := h.parseTimeRangeParams(c)

	topPerformers, err := h.queryEngine.QueryTopPerformers(
		c.Request().Context(),
		metric,
		limit,
		startTime,
		endTime,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to query top performers", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"metric":         metric,
		"limit":          limit,
		"top_performers": topPerformers,
	})
}

// GetComparison compares metrics across multiple entities
func (h *AnalyticsHandlers) GetComparison(c echo.Context) error {
	var req struct {
		Metric   string                   `json:"metric"`
		Category analytics.MetricCategory `json:"category"`
		Entities []string                 `json:"entities"`
	}

	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if req.Metric == "" || len(req.Entities) == 0 {
		return apis.NewBadRequestError("Metric and entities are required", nil)
	}

	startTime, endTime, _ := h.parseTimeRangeParams(c)

	comparison, err := h.queryEngine.QueryComparison(
		c.Request().Context(),
		req.Metric,
		req.Category,
		req.Entities,
		startTime,
		endTime,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to query comparison", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"metric":     req.Metric,
		"category":   req.Category,
		"comparison": comparison,
	})
}

// RecordMetric manually records a metric (for testing/debugging)
func (h *AnalyticsHandlers) RecordMetric(c echo.Context) error {
	var metric analytics.Metric
	if err := c.Bind(&metric); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if err := h.collector.RecordMetric(c.Request().Context(), &metric); err != nil {
		return apis.NewBadRequestError("Failed to record metric", err)
	}

	return c.JSON(http.StatusCreated, metric)
}

// GetTimeSeries retrieves time series data for a metric
func (h *AnalyticsHandlers) GetTimeSeries(c echo.Context) error {
	metric := c.QueryParam("metric")
	if metric == "" {
		return apis.NewBadRequestError("Metric name is required", nil)
	}

	category := analytics.MetricCategory(c.QueryParam("category"))
	startTime, endTime, interval := h.parseTimeRangeParams(c)

	req := &analytics.QueryRequest{
		Metric:      metric,
		Category:    category,
		StartTime:   &startTime,
		EndTime:     &endTime,
		Interval:    interval,
		Aggregation: c.QueryParam("aggregation"),
	}

	if req.Aggregation == "" {
		req.Aggregation = "avg"
	}

	resp, err := h.queryEngine.Execute(c.Request().Context(), req)
	if err != nil {
		return apis.NewBadRequestError("Failed to query time series", err)
	}

	return c.JSON(http.StatusOK, resp)
}

// GetHealth returns analytics system health
func (h *AnalyticsHandlers) GetHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":  "healthy",
		"service": "analytics",
		"timestamp": time.Now(),
	})
}

// Helper methods

// parseTimeRangeParams parses time range query parameters
func (h *AnalyticsHandlers) parseTimeRangeParams(c echo.Context) (time.Time, time.Time, string) {
	// Default to last 24 hours
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)
	interval := "1h"

	// Parse start_time
	if startStr := c.QueryParam("start_time"); startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			startTime = parsed
		}
	}

	// Parse end_time
	if endStr := c.QueryParam("end_time"); endStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endStr); err == nil {
			endTime = parsed
		}
	}

	// Parse period shorthand (e.g., "1h", "24h", "7d")
	if period := c.QueryParam("period"); period != "" {
		duration, err := h.parsePeriod(period)
		if err == nil {
			endTime = time.Now()
			startTime = endTime.Add(-duration)
		}
	}

	// Parse interval
	if intervalParam := c.QueryParam("interval"); intervalParam != "" {
		interval = intervalParam
	} else {
		// Auto-select interval based on time range
		duration := endTime.Sub(startTime)
		if duration <= 1*time.Hour {
			interval = "1m"
		} else if duration <= 24*time.Hour {
			interval = "1h"
		} else if duration <= 7*24*time.Hour {
			interval = "6h"
		} else {
			interval = "1d"
		}
	}

	return startTime, endTime, interval
}

// parsePeriod parses period string to duration
func (h *AnalyticsHandlers) parsePeriod(period string) (time.Duration, error) {
	switch period {
	case "1h":
		return 1 * time.Hour, nil
	case "6h":
		return 6 * time.Hour, nil
	case "12h":
		return 12 * time.Hour, nil
	case "24h", "1d":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	case "30d":
		return 30 * 24 * time.Hour, nil
	default:
		return 24 * time.Hour, nil // Default to 24 hours
	}
}

// GetCollector returns the collector instance
func (h *AnalyticsHandlers) GetCollector() *analytics.Collector {
	return h.collector
}
