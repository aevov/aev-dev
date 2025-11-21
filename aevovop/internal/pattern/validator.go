package pattern

import (
	"context"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
)

// Validator handles pattern validation
type Validator struct {
	app *pocketbase.PocketBase
}

// NewValidator creates a new pattern validator
func NewValidator(app *pocketbase.PocketBase) *Validator {
	return &Validator{app: app}
}

// Validate validates a pattern using quality checks and optional consensus
func (v *Validator) Validate(ctx context.Context, req *ValidationRequest) (*ValidationResult, error) {
	var pattern *Pattern
	var err error

	if req.Pattern != nil {
		pattern = req.Pattern
	} else if req.PatternID != "" {
		pattern, err = v.getPattern(ctx, req.PatternID)
		if err != nil {
			return nil, fmt.Errorf("failed to get pattern: %w", err)
		}
	} else {
		return nil, fmt.Errorf("either pattern or pattern_id must be provided")
	}

	// Perform validation checks
	isValid := v.performValidationChecks(pattern)
	confidence := v.calculateValidationConfidence(pattern)

	result := &ValidationResult{
		PatternID:  pattern.PatternID,
		IsValid:    isValid,
		Confidence: confidence,
		Consensus:  false, // Will be set by consensus layer
		Validators: 1,     // Self-validation
		Timestamp:  time.Now(),
	}

	return result, nil
}

// performValidationChecks runs validation checks on a pattern
func (v *Validator) performValidationChecks(pattern *Pattern) bool {
	// Check 1: Pattern must have valid category
	validCategories := map[string]bool{
		"nlp":       true,
		"reasoning": true,
		"code":      true,
		"creative":  true,
		"factual":   true,
		"custom":    true,
	}

	if !validCategories[pattern.Category] {
		return false
	}

	// Check 2: Pattern data must not be empty
	if len(pattern.PatternData) == 0 {
		return false
	}

	// Check 3: Confidence must be within valid range
	if pattern.Confidence < 0 || pattern.Confidence > 1 {
		return false
	}

	// Check 4: Quality score must be within valid range
	if pattern.QualityScore < 0 || pattern.QualityScore > 100 {
		return false
	}

	// All checks passed
	return true
}

// calculateValidationConfidence calculates confidence score for validation
func (v *Validator) calculateValidationConfidence(pattern *Pattern) float64 {
	confidence := 0.0

	// Factor 1: Pattern confidence (40% weight)
	confidence += pattern.Confidence * 0.4

	// Factor 2: Quality score (30% weight)
	confidence += (pattern.QualityScore / 100) * 0.3

	// Factor 3: Keyword richness (20% weight)
	keywordScore := float64(len(pattern.Keywords)) / 10.0
	if keywordScore > 1.0 {
		keywordScore = 1.0
	}
	confidence += keywordScore * 0.2

	// Factor 4: Pattern data completeness (10% weight)
	dataScore := float64(len(pattern.PatternData)) / 5.0
	if dataScore > 1.0 {
		dataScore = 1.0
	}
	confidence += dataScore * 0.1

	return confidence
}

// getPattern retrieves a pattern from the database
func (v *Validator) getPattern(ctx context.Context, patternID string) (*Pattern, error) {
	record, err := v.app.Dao().FindFirstRecordByFilter(
		"patterns",
		"pattern_id = {:patternID}",
		map[string]interface{}{"patternID": patternID},
	)

	if err != nil {
		return nil, fmt.Errorf("pattern not found: %w", err)
	}

	pattern := &Pattern{
		ID:          record.Id,
		PatternID:   record.GetString("pattern_id"),
		Category:    record.GetString("category"),
		Subcategory: record.GetString("subcategory"),
		Confidence:  record.GetFloat("confidence"),
		QualityScore: record.GetFloat("quality_score"),
		Status:      record.GetString("status"),
		CreatedAt:   record.Created.Time(),
		UpdatedAt:   record.Updated.Time(),
	}

	return pattern, nil
}
