package analytics

import (
	"context"
	"testing"
	"time"
)

// TestTimeRangeQueryMatchesTheStoredDateLayout: a metric recorded inside the
// queried window comes back, and the same metric outside the window reads 0.
// The window params were formatted RFC3339 while the stored timestamp column
// holds PocketBase's date layout, and the DAO compares a date column as text,
// so every window read 0 whatever was recorded. The outside read is the control
// that proves the window is still applied: a read that dropped the timestamp
// predicate would also return the recorded value.
func TestTimeRangeQueryMatchesTheStoredDateLayout(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())
	qe := NewQueryEngine(app, c)

	recorded := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	if err := c.RecordMetric(ctx, &Metric{
		Name:      "requests_total",
		Type:      MetricTypeCounter,
		Category:  CategorySystem,
		Value:     40,
		Timestamp: recorded,
	}); err != nil {
		t.Fatalf("record metric: %v", err)
	}

	start := recorded.Add(-time.Hour)
	end := recorded.Add(time.Hour)
	resp, err := qe.Execute(ctx, &QueryRequest{
		Metric:      "requests_total",
		Category:    CategorySystem,
		StartTime:   &start,
		EndTime:     &end,
		Aggregation: "sum",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	got, ok := resp.Result.(float64)
	if !ok {
		t.Fatalf("result is %T, want float64", resp.Result)
	}
	if got != 40 {
		t.Errorf("inside the window result = %v, want 40", got)
	}

	outStart := recorded.Add(-48 * time.Hour)
	outEnd := recorded.Add(-24 * time.Hour)
	outside, err := qe.Execute(ctx, &QueryRequest{
		Metric:      "requests_total",
		Category:    CategorySystem,
		StartTime:   &outStart,
		EndTime:     &outEnd,
		Aggregation: "sum",
	})
	if err != nil {
		t.Fatalf("execute outside the window: %v", err)
	}

	if outsideResult, ok := outside.Result.(float64); !ok || outsideResult != 0 {
		t.Errorf("outside the window result = %v, want 0", outside.Result)
	}
}

// TestTimeSeriesBucketsMatchTheStoredDateLayout: the same window fix reaches the
// bucketed path that GET /analytics/nodes/:nodeID/performance and
// /analytics/trends read. Four hourly buckets across the recorded hour return
// four points with the recorded value in the one bucket that spans it; before
// the correction all four read 0. The recorded minute is off the hour boundary
// on purpose: both ends of a bucket are inclusive, so a row exactly at a
// boundary is read by the two buckets that meet there.
func TestTimeSeriesBucketsMatchTheStoredDateLayout(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())
	qe := NewQueryEngine(app, c)

	recorded := time.Date(2026, 12, 18, 12, 30, 0, 0, time.UTC)
	if err := c.RecordMetric(ctx, &Metric{
		Name:      "node_requests",
		Type:      MetricTypeCounter,
		Category:  CategoryNode,
		Value:     7,
		Timestamp: recorded,
	}); err != nil {
		t.Fatalf("record metric: %v", err)
	}

	// The window starts on an hour boundary so the four buckets are 10:00, 11:00,
	// 12:00 and 13:00, and the recorded minute 12:30 falls inside exactly one of
	// them.
	start := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	end := start.Add(4 * time.Hour)
	series, err := qe.executeTimeSeriesQuery(ctx, &QueryRequest{
		Metric:      "node_requests",
		Category:    CategoryNode,
		StartTime:   &start,
		EndTime:     &end,
		Interval:    "1h",
		Aggregation: "sum",
	})
	if err != nil {
		t.Fatalf("time series: %v", err)
	}

	if len(series.DataPoints) != 4 {
		t.Fatalf("data points = %d, want 4 hourly buckets", len(series.DataPoints))
	}

	bucket := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	nonZero := 0
	for _, point := range series.DataPoints {
		if point.Value != 0 {
			nonZero++
			if !point.Timestamp.Equal(bucket) {
				t.Errorf("non-zero point at %s, want the bucket starting %s", point.Timestamp.Format(time.RFC3339), bucket.Format(time.RFC3339))
			}
			if point.Value != 7 {
				t.Errorf("point value = %v, want 7", point.Value)
			}
		}
	}
	if nonZero != 1 {
		t.Errorf("non-zero points = %d, want exactly the one bucket that holds the recorded minute", nonZero)
	}
}

// TestAQueryPathReportsAFailedReadInsteadOfAnEmptySet: four query paths dropped
// a read that failed and published what was left — a series with a hole in it,
// a trend map missing a metric, a comparison missing an entity — with no
// indication that anything went unread. The collection the query engine reads is
// deleted so every one of those reads fails, and each path is asserted on
// separately so a mutation at one site does not hide the other three.
func TestAQueryPathReportsAFailedReadInsteadOfAnEmptySet(t *testing.T) {
	app := bootstrapApp(t)
	ctx := context.Background()
	c := NewCollector(app, DefaultCollectorConfig())
	qe := NewQueryEngine(app, c)

	collection, err := app.Dao().FindCollectionByNameOrId("system_analytics")
	if err != nil {
		t.Fatalf("find system_analytics: %v", err)
	}
	if err := app.Dao().DeleteCollection(collection); err != nil {
		t.Fatalf("delete system_analytics: %v", err)
	}

	start := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	end := start.Add(4 * time.Hour)

	req := &QueryRequest{
		Metric:      "requests_total",
		Category:    CategorySystem,
		StartTime:   &start,
		EndTime:     &end,
		Interval:    "1h",
		Aggregation: "sum",
	}
	series, err := qe.executeTimeSeriesQuery(ctx, req)
	if err == nil {
		t.Errorf("executeTimeSeriesQuery on a deleted collection returned %d data points instead of an error", len(series.DataPoints))
	}

	nodeSeries, err := qe.QueryNodePerformance(ctx, "val_acceptance000000000000000000000000000", start, end, "1h")
	if err == nil {
		t.Errorf("QueryNodePerformance on a deleted collection returned %d series instead of an error", len(nodeSeries))
	}

	trends, err := qe.QuerySystemTrends(ctx, start, end, "1h")
	if err == nil {
		t.Errorf("QuerySystemTrends on a deleted collection returned %d series instead of an error", len(trends))
	}

	comparison, err := qe.QueryComparison(ctx, "requests_total", CategorySystem, []string{"aev0000000000000000000000000000000000000"}, start, end)
	if err == nil {
		t.Errorf("QueryComparison on a deleted collection returned %d entities instead of an error", len(comparison))
	}
}
