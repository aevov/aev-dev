package pattern

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Searcher handles pattern search operations
type Searcher struct {
	app *pocketbase.PocketBase
}

// NewSearcher creates a new pattern searcher
func NewSearcher(app *pocketbase.PocketBase) *Searcher {
	return &Searcher{app: app}
}

// Search searches for patterns based on query
func (s *Searcher) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	// Build filter
	filters := []string{}
	params := map[string]interface{}{}

	// Category filter
	if req.Category != "" {
		filters = append(filters, "category = {:category}")
		params["category"] = req.Category
	}

	// Confidence filter
	if req.MinConfidence > 0 {
		filters = append(filters, "confidence >= {:minConfidence}")
		params["minConfidence"] = req.MinConfidence
	}

	// Status filter (only active patterns)
	filters = append(filters, "status = 'active'")

	// Combine filters
	filter := strings.Join(filters, " && ")
	if filter == "" {
		filter = ""
	}

	// Set defaults
	limit := req.Limit
	if limit == 0 {
		limit = 50
	}

	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	// Execute query
	records, err := s.app.Dao().FindRecordsByFilter(
		"patterns",
		filter,
		"-created",
		limit,
		offset,
		params,
	)

	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Convert records to patterns
	patterns := make([]*Pattern, 0, len(records))
	for _, record := range records {
		pattern := s.recordToPattern(record)

		// Filter by query if provided
		if req.Query != "" {
			if s.matchesQuery(pattern, req.Query) {
				patterns = append(patterns, pattern)
			}
		} else {
			patterns = append(patterns, pattern)
		}
	}

	response := &SearchResponse{
		Patterns: patterns,
		Total:    len(patterns),
		Query:    req.Query,
	}

	return response, nil
}

// matchesQuery checks if a pattern matches the search query
func (s *Searcher) matchesQuery(pattern *Pattern, query string) bool {
	query = strings.ToLower(query)

	// Check keywords
	for _, keyword := range pattern.Keywords {
		if strings.Contains(strings.ToLower(keyword), query) {
			return true
		}
	}

	// Check pattern data
	for key, value := range pattern.PatternData {
		if strings.Contains(strings.ToLower(key), query) {
			return true
		}
		if strValue, ok := value.(string); ok {
			if strings.Contains(strings.ToLower(strValue), query) {
				return true
			}
		}
	}

	return false
}

// recordToPattern converts a database record to a Pattern
func (s *Searcher) recordToPattern(record *models.Record) *Pattern {
	pattern := &Pattern{
		ID:           record.Id,
		PatternID:    record.GetString("pattern_id"),
		Category:     record.GetString("category"),
		Subcategory:  record.GetString("subcategory"),
		Confidence:   record.GetFloat("confidence"),
		SourceModel:  record.GetString("source_model"),
		QualityScore: record.GetFloat("quality_score"),
		UsageCount:   int(record.GetInt("usage_count")),
		Synced:       record.GetBool("synced"),
		Status:       record.GetString("status"),
		CreatedAt:    record.Created.Time(),
		UpdatedAt:    record.Updated.Time(),
	}

	// Parse pattern_data JSON
	patternDataStr := record.GetString("pattern_data")
	if patternDataStr != "" {
		var patternData map[string]interface{}
		if err := json.Unmarshal([]byte(patternDataStr), &patternData); err == nil {
			pattern.PatternData = patternData
		}
	}

	// Parse keywords JSON
	keywordsStr := record.GetString("keywords")
	if keywordsStr != "" {
		var keywords []string
		if err := json.Unmarshal([]byte(keywordsStr), &keywords); err == nil {
			pattern.Keywords = keywords
		}
	}

	// Parse embedding JSON
	embeddingStr := record.GetString("embedding")
	if embeddingStr != "" {
		var embedding []float64
		if err := json.Unmarshal([]byte(embeddingStr), &embedding); err == nil {
			pattern.Embedding = embedding
		}
	}

	return pattern
}
