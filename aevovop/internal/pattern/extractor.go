package pattern

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Extractor handles pattern extraction from text
type Extractor struct {
	app *pocketbase.PocketBase
}

// NewExtractor creates a new pattern extractor
func NewExtractor(app *pocketbase.PocketBase) *Extractor {
	return &Extractor{app: app}
}

// Extract extracts patterns from text using the specified strategy
func (e *Extractor) Extract(ctx context.Context, req *ExtractionRequest) (*ExtractionResponse, error) {
	startTime := time.Now()

	var patterns []*Pattern
	var err error

	switch req.Strategy {
	case "keyword":
		patterns, err = e.extractKeywordPatterns(req.Text)
	case "semantic":
		patterns, err = e.extractSemanticPatterns(req.Text)
	case "structural":
		patterns, err = e.extractStructuralPatterns(req.Text)
	case "hybrid":
		patterns, err = e.extractHybridPatterns(req.Text)
	default:
		patterns, err = e.extractHybridPatterns(req.Text)
	}

	if err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	// Store patterns in database
	for _, pattern := range patterns {
		if err := e.storePattern(ctx, pattern); err != nil {
			// Log error but continue with other patterns
			continue
		}
	}

	extractionTime := time.Since(startTime).Milliseconds()

	return &ExtractionResponse{
		Patterns:       patterns,
		TotalPatterns:  len(patterns),
		ExtractionTime: extractionTime,
		Strategy:       req.Strategy,
	}, nil
}

// extractKeywordPatterns extracts patterns based on keyword analysis
func (e *Extractor) extractKeywordPatterns(text string) ([]*Pattern, error) {
	patterns := []*Pattern{}

	// Simple keyword extraction using regex
	words := strings.Fields(text)
	wordFreq := make(map[string]int)

	for _, word := range words {
		// Clean and lowercase
		cleaned := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(word, ""))
		if len(cleaned) > 3 { // Ignore short words
			wordFreq[cleaned]++
		}
	}

	// Create patterns from high-frequency keywords
	for keyword, freq := range wordFreq {
		if freq >= 2 { // Minimum frequency threshold
			pattern := &Pattern{
				PatternID:   e.generatePatternID(keyword),
				Category:    "nlp",
				Subcategory: "keyword",
				PatternData: map[string]interface{}{
					"keyword":   keyword,
					"frequency": freq,
					"context":   text,
				},
				Keywords:     []string{keyword},
				Confidence:   float64(freq) / float64(len(words)),
				QualityScore: 50.0,
				Status:       "active",
				Synced:       false,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			patterns = append(patterns, pattern)
		}
	}

	return patterns, nil
}

// extractSemanticPatterns extracts patterns based on semantic analysis
func (e *Extractor) extractSemanticPatterns(text string) ([]*Pattern, error) {
	patterns := []*Pattern{}

	// Sentence extraction
	sentences := strings.Split(text, ".")
	for i, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) > 10 {
			pattern := &Pattern{
				PatternID:   e.generatePatternID(fmt.Sprintf("semantic_%d", i)),
				Category:    "nlp",
				Subcategory: "semantic",
				PatternData: map[string]interface{}{
					"sentence": sentence,
					"position": i,
					"length":   len(sentence),
				},
				Keywords:     extractKeywords(sentence),
				Confidence:   0.7,
				QualityScore: 60.0,
				Status:       "active",
				Synced:       false,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			patterns = append(patterns, pattern)
		}
	}

	return patterns, nil
}

// extractStructuralPatterns extracts patterns based on structural analysis
func (e *Extractor) extractStructuralPatterns(text string) ([]*Pattern, error) {
	patterns := []*Pattern{}

	// Look for code blocks
	codeBlockRegex := regexp.MustCompile("```([\\s\\S]*?)```")
	codeBlocks := codeBlockRegex.FindAllString(text, -1)

	for i, block := range codeBlocks {
		pattern := &Pattern{
			PatternID:   e.generatePatternID(fmt.Sprintf("code_%d", i)),
			Category:    "code",
			Subcategory: "block",
			PatternData: map[string]interface{}{
				"code":     block,
				"position": i,
			},
			Keywords:     []string{"code", "block"},
			Confidence:   0.9,
			QualityScore: 80.0,
			Status:       "active",
			Synced:       false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		patterns = append(patterns, pattern)
	}

	// Look for lists
	listRegex := regexp.MustCompile(`(?m)^\s*[-*]\s+(.+)$`)
	listItems := listRegex.FindAllStringSubmatch(text, -1)

	if len(listItems) > 0 {
		items := []string{}
		for _, match := range listItems {
			if len(match) > 1 {
				items = append(items, match[1])
			}
		}

		pattern := &Pattern{
			PatternID:   e.generatePatternID("list_structure"),
			Category:    "reasoning",
			Subcategory: "list",
			PatternData: map[string]interface{}{
				"items": items,
				"count": len(items),
			},
			Keywords:     []string{"list", "items"},
			Confidence:   0.85,
			QualityScore: 75.0,
			Status:       "active",
			Synced:       false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

// extractHybridPatterns combines multiple extraction strategies
func (e *Extractor) extractHybridPatterns(text string) ([]*Pattern, error) {
	allPatterns := []*Pattern{}

	// Combine all strategies
	keywordPatterns, _ := e.extractKeywordPatterns(text)
	semanticPatterns, _ := e.extractSemanticPatterns(text)
	structuralPatterns, _ := e.extractStructuralPatterns(text)

	allPatterns = append(allPatterns, keywordPatterns...)
	allPatterns = append(allPatterns, semanticPatterns...)
	allPatterns = append(allPatterns, structuralPatterns...)

	// Deduplicate and rank patterns
	uniquePatterns := deduplicatePatterns(allPatterns)

	return uniquePatterns, nil
}

// storePattern saves a pattern to the database
func (e *Extractor) storePattern(ctx context.Context, pattern *Pattern) error {
	collection, err := e.app.Dao().FindCollectionByNameOrId("patterns")
	if err != nil {
		return fmt.Errorf("collection not found: %w", err)
	}

	record := models.NewRecord(collection)

	// Marshal pattern_data to JSON
	patternDataJSON, err := json.Marshal(pattern.PatternData)
	if err != nil {
		return fmt.Errorf("failed to marshal pattern data: %w", err)
	}

	// Marshal keywords to JSON
	keywordsJSON, err := json.Marshal(pattern.Keywords)
	if err != nil {
		return fmt.Errorf("failed to marshal keywords: %w", err)
	}

	record.Set("pattern_id", pattern.PatternID)
	record.Set("category", pattern.Category)
	record.Set("subcategory", pattern.Subcategory)
	record.Set("pattern_data", string(patternDataJSON))
	record.Set("keywords", string(keywordsJSON))
	record.Set("confidence", pattern.Confidence)
	record.Set("quality_score", pattern.QualityScore)
	record.Set("usage_count", 0)
	record.Set("synced", false)
	record.Set("status", pattern.Status)

	if err := e.app.Dao().SaveRecord(record); err != nil {
		return fmt.Errorf("failed to save record: %w", err)
	}

	pattern.ID = record.Id

	return nil
}

// generatePatternID generates a unique pattern ID
func (e *Extractor) generatePatternID(input string) string {
	hash := sha256.Sum256([]byte(input + time.Now().String()))
	return hex.EncodeToString(hash[:])[:16]
}

// Helper functions

func extractKeywords(text string) []string {
	words := strings.Fields(text)
	keywords := []string{}
	seen := make(map[string]bool)

	for _, word := range words {
		cleaned := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(word, ""))
		if len(cleaned) > 3 && !seen[cleaned] {
			keywords = append(keywords, cleaned)
			seen[cleaned] = true
		}
	}

	return keywords
}

func deduplicatePatterns(patterns []*Pattern) []*Pattern {
	seen := make(map[string]bool)
	unique := []*Pattern{}

	for _, pattern := range patterns {
		if !seen[pattern.PatternID] {
			unique = append(unique, pattern)
			seen[pattern.PatternID] = true
		}
	}

	return unique
}
