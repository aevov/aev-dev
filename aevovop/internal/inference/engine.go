package inference

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Engine handles local AI inference
type Engine struct {
	app        *pocketbase.PocketBase
	modelCache map[string]*AEVModel
}

// NewEngine creates a new inference engine
func NewEngine(app *pocketbase.PocketBase) *Engine {
	return &Engine{
		app:        app,
		modelCache: make(map[string]*AEVModel),
	}
}

// Execute performs inference on a query
func (e *Engine) Execute(ctx context.Context, req *InferenceRequest) (*InferenceResponse, error) {
	startTime := time.Now()

	// Load model
	model, err := e.LoadModel(ctx, req.ModelID)
	if err != nil {
		return nil, fmt.Errorf("failed to load model: %w", err)
	}

	// Match patterns
	matches, err := e.MatchPatterns(ctx, req.Query, model)
	if err != nil {
		return nil, fmt.Errorf("failed to match patterns: %w", err)
	}

	// Generate response
	response, reasoning, err := e.GenerateResponse(ctx, matches, req.Query, req.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to generate response: %w", err)
	}

	// Calculate confidence
	confidence := e.calculateConfidence(matches)

	// Create session ID
	sessionID := e.generateSessionID(req.Query)

	// Get pattern IDs
	patternIDs := make([]string, len(matches))
	for i, match := range matches {
		patternIDs[i] = match.PatternID
	}

	executionTime := time.Since(startTime).Milliseconds()

	result := &InferenceResponse{
		SessionID:       sessionID,
		Query:           req.Query,
		Response:        response,
		MatchedPatterns: patternIDs,
		Confidence:      confidence,
		ExecutionTime:   executionTime,
		ReasoningTrace:  reasoning,
	}

	// Store session
	if err := e.storeSession(ctx, req, result, model.ID); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to store session: %v\n", err)
	}

	return result, nil
}

// LoadModel loads an AEV model into memory
func (e *Engine) LoadModel(ctx context.Context, modelID string) (*AEVModel, error) {
	// Check cache first
	if cached, ok := e.modelCache[modelID]; ok {
		return cached, nil
	}

	// Load from database
	record, err := e.app.Dao().FindFirstRecordByFilter(
		"aev_models",
		"model_name = {:modelID} || id = {:modelID}",
		map[string]interface{}{"modelID": modelID},
	)

	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Parse model data
	modelDataStr := record.GetString("model_data")
	var modelData map[string]interface{}
	if err := json.Unmarshal([]byte(modelDataStr), &modelData); err != nil {
		return nil, fmt.Errorf("failed to parse model data: %w", err)
	}

	// Parse pattern refs
	patternRefsStr := record.GetString("pattern_refs")
	var patternRefs []string
	if err := json.Unmarshal([]byte(patternRefsStr), &patternRefs); err != nil {
		// If not JSON array, treat as comma-separated string
		patternRefs = []string{}
	}

	model := &AEVModel{
		ID:          record.Id,
		Name:        record.GetString("model_name"),
		Version:     record.GetString("version"),
		Type:        record.GetString("model_type"),
		PatternRefs: patternRefs,
		ModelData:   modelData,
		LoadedAt:    time.Now(),
	}

	// Cache the model
	e.modelCache[modelID] = model

	return model, nil
}

// MatchPatterns finds relevant patterns for a query
func (e *Engine) MatchPatterns(ctx context.Context, query string, model *AEVModel) ([]*PatternMatch, error) {
	matches := []*PatternMatch{}

	// Get patterns associated with the model
	if len(model.PatternRefs) > 0 {
		// Load specific patterns
		for _, patternID := range model.PatternRefs {
			pattern, err := e.getPattern(ctx, patternID)
			if err != nil {
				continue
			}

			similarity := e.calculateSimilarity(query, pattern)
			if similarity > 0.3 { // Minimum similarity threshold
				match := &PatternMatch{
					PatternID:  pattern.GetString("pattern_id"),
					Category:   pattern.GetString("category"),
					Similarity: similarity,
					Data:       make(map[string]interface{}),
				}

				// Parse pattern data
				patternDataStr := pattern.GetString("pattern_data")
				if err := json.Unmarshal([]byte(patternDataStr), &match.Data); err == nil {
					matches = append(matches, match)
				}
			}
		}
	} else {
		// Fallback: search all patterns
		patterns, err := e.app.Dao().FindRecordsByFilter(
			"patterns",
			"status = 'active'",
			"-confidence",
			10,
			0,
		)

		if err != nil {
			return matches, nil // Return empty matches on error
		}

		for _, pattern := range patterns {
			similarity := e.calculateSimilarity(query, pattern)
			if similarity > 0.3 {
				match := &PatternMatch{
					PatternID:  pattern.GetString("pattern_id"),
					Category:   pattern.GetString("category"),
					Similarity: similarity,
					Data:       make(map[string]interface{}),
				}

				patternDataStr := pattern.GetString("pattern_data")
				if err := json.Unmarshal([]byte(patternDataStr), &match.Data); err == nil {
					matches = append(matches, match)
				}
			}
		}
	}

	return matches, nil
}

// GenerateResponse synthesizes a response from matched patterns
func (e *Engine) GenerateResponse(ctx context.Context, matches []*PatternMatch, query string, context map[string]interface{}) (string, *ReasoningTrace, error) {
	if len(matches) == 0 {
		return "I don't have enough information to answer that question accurately.", nil, nil
	}

	// Build reasoning trace
	trace := &ReasoningTrace{
		Steps: []ReasoningStep{},
	}

	// Step 1: Analyze query
	trace.Steps = append(trace.Steps, ReasoningStep{
		StepNumber:  1,
		Description: "Analyzed query and identified key concepts",
		Confidence:  0.9,
		Data: map[string]interface{}{
			"query": query,
		},
	})

	// Step 2: Pattern matching
	trace.Steps = append(trace.Steps, ReasoningStep{
		StepNumber:  2,
		Description: fmt.Sprintf("Matched %d relevant patterns", len(matches)),
		Confidence:  e.calculateConfidence(matches),
		Data: map[string]interface{}{
			"pattern_count": len(matches),
		},
	})

	// Generate response based on best match
	bestMatch := matches[0]
	response := e.synthesizeFromPattern(bestMatch, query)

	// Step 3: Response synthesis
	trace.Steps = append(trace.Steps, ReasoningStep{
		StepNumber:  3,
		Description: "Synthesized response from patterns",
		PatternUsed: bestMatch.PatternID,
		Confidence:  bestMatch.Similarity,
		Data: map[string]interface{}{
			"pattern_category": bestMatch.Category,
		},
	})

	trace.Explanation = fmt.Sprintf("Generated response by analyzing %d patterns with an average confidence of %.2f", len(matches), e.calculateConfidence(matches))

	return response, trace, nil
}

// synthesizeFromPattern creates a response from a pattern match
func (e *Engine) synthesizeFromPattern(match *PatternMatch, query string) string {
	// Extract relevant information from pattern data
	response := "Based on the available patterns, "

	// Try to extract useful information from pattern data
	if content, ok := match.Data["content"].(string); ok {
		response += content
	} else if sentence, ok := match.Data["sentence"].(string); ok {
		response += sentence
	} else if keyword, ok := match.Data["keyword"].(string); ok {
		response += fmt.Sprintf("the key concept is: %s", keyword)
	} else {
		response += "here's what I found relevant to your query."
	}

	return response
}

// calculateSimilarity calculates similarity between query and pattern
func (e *Engine) calculateSimilarity(query string, pattern *models.Record) float64 {
	queryLower := strings.ToLower(query)

	// Get pattern keywords
	keywordsStr := pattern.GetString("keywords")
	var keywords []string
	json.Unmarshal([]byte(keywordsStr), &keywords)

	matchCount := 0
	for _, keyword := range keywords {
		if strings.Contains(queryLower, strings.ToLower(keyword)) {
			matchCount++
		}
	}

	if len(keywords) == 0 {
		return 0.5 // Default similarity
	}

	// Calculate similarity as ratio of matched keywords
	similarity := float64(matchCount) / float64(len(keywords))

	// Boost by pattern confidence
	confidence := pattern.GetFloat("confidence")
	similarity = (similarity + confidence) / 2

	return similarity
}

// calculateConfidence calculates overall confidence from matches
func (e *Engine) calculateConfidence(matches []*PatternMatch) float64 {
	if len(matches) == 0 {
		return 0.0
	}

	totalSimilarity := 0.0
	for _, match := range matches {
		totalSimilarity += match.Similarity
	}

	return totalSimilarity / float64(len(matches))
}

// generateSessionID generates a unique session ID
func (e *Engine) generateSessionID(query string) string {
	hash := sha256.Sum256([]byte(query + time.Now().String()))
	return hex.EncodeToString(hash[:])[:16]
}

// getPattern retrieves a pattern by ID
func (e *Engine) getPattern(ctx context.Context, patternID string) (*models.Record, error) {
	return e.app.Dao().FindFirstRecordByFilter(
		"patterns",
		"pattern_id = {:patternID} || id = {:patternID}",
		map[string]interface{}{"patternID": patternID},
	)
}

// storeSession stores the inference session in the database
func (e *Engine) storeSession(ctx context.Context, req *InferenceRequest, resp *InferenceResponse, modelID string) error {
	collection, err := e.app.Dao().FindCollectionByNameOrId("inference_sessions")
	if err != nil {
		return err
	}

	record := models.NewRecord(collection)

	// Marshal reasoning trace
	reasoningJSON, _ := json.Marshal(resp.ReasoningTrace)
	contextJSON, _ := json.Marshal(req.Context)
	matchedPatternsJSON, _ := json.Marshal(resp.MatchedPatterns)

	record.Set("session_id", resp.SessionID)
	record.Set("query", req.Query)
	record.Set("response", resp.Response)
	record.Set("confidence_score", resp.Confidence)
	record.Set("execution_time_ms", resp.ExecutionTime)
	record.Set("reasoning_trace", string(reasoningJSON))
	record.Set("context", string(contextJSON))

	return e.app.Dao().SaveRecord(record)
}
