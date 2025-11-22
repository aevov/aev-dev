package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/models"
)

// ModelHandlers contains all model-related HTTP handlers
type ModelHandlers struct {
	app *pocketbase.PocketBase
}

// NewModelHandlers creates new model handlers
func NewModelHandlers(app *pocketbase.PocketBase) *ModelHandlers {
	return &ModelHandlers{
		app: app,
	}
}

// CompileRequest represents a model compilation request
type CompileRequest struct {
	Name        string                 `json:"name"`
	PatternIDs  []string               `json:"pattern_ids"`
	Config      map[string]interface{} `json:"config"`
	Description string                 `json:"description"`
}

// EvolveRequest represents a model evolution request
type EvolveRequest struct {
	BaseModelID string                 `json:"base_model_id"`
	NewPatterns []string               `json:"new_patterns"`
	Config      map[string]interface{} `json:"config"`
}

// Compile compiles patterns into a model
func (h *ModelHandlers) Compile(c echo.Context) error {
	var req CompileRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if req.Name == "" {
		return apis.NewBadRequestError("Model name is required", nil)
	}

	if len(req.PatternIDs) == 0 {
		return apis.NewBadRequestError("At least one pattern is required", nil)
	}

	// Retrieve patterns from database
	patterns, err := h.getPatterns(req.PatternIDs)
	if err != nil {
		return apis.NewBadRequestError("Failed to retrieve patterns", err)
	}

	if len(patterns) == 0 {
		return apis.NewBadRequestError("No valid patterns found", nil)
	}

	// Generate model ID
	modelID := h.generateModelID(req.Name, patterns)

	// Compile patterns into model structure
	compiledModel := h.compilePatterns(patterns, req.Config)

	// Serialize compiled model
	modelData, err := json.Marshal(compiledModel)
	if err != nil {
		return apis.NewBadRequestError("Failed to serialize model", err)
	}

	// Calculate model hash
	modelHash := h.calculateHash(modelData)

	// Create model record
	collection, err := h.app.Dao().FindCollectionByNameOrId("aev_models")
	if err != nil {
		return apis.NewBadRequestError("Collection not found", err)
	}

	record := models.NewRecord(collection)
	record.Set("model_id", modelID)
	record.Set("name", req.Name)
	record.Set("version", "1.0.0")
	record.Set("description", req.Description)
	record.Set("pattern_count", len(patterns))
	record.Set("size", len(modelData))
	record.Set("hash", modelHash)
	record.Set("status", "compiled")
	record.Set("config", req.Config)
	record.Set("pattern_ids", req.PatternIDs)

	// Save model record
	if err := h.app.Dao().SaveRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to save model", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"model_id":      modelID,
		"name":          req.Name,
		"version":       "1.0.0",
		"pattern_count": len(patterns),
		"size":          len(modelData),
		"hash":          modelHash,
		"compiled_at":   time.Now(),
		"status":        "compiled",
	})
}

// Evolve evolves an existing model with new patterns
func (h *ModelHandlers) Evolve(c echo.Context) error {
	var req EvolveRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if req.BaseModelID == "" {
		return apis.NewBadRequestError("Base model ID is required", nil)
	}

	// Retrieve base model
	baseModel, err := h.app.Dao().FindFirstRecordByFilter(
		"aev_models",
		"model_id = {:modelID}",
		map[string]interface{}{"modelID": req.BaseModelID},
	)
	if err != nil {
		return apis.NewNotFoundError("Base model not found", err)
	}

	// Get existing pattern IDs
	existingPatternIDs := baseModel.GetStringSlice("pattern_ids")

	// Merge with new patterns
	allPatternIDs := append(existingPatternIDs, req.NewPatterns...)

	// Remove duplicates
	uniquePatternIDs := h.uniqueStrings(allPatternIDs)

	// Retrieve all patterns
	patterns, err := h.getPatterns(uniquePatternIDs)
	if err != nil {
		return apis.NewBadRequestError("Failed to retrieve patterns", err)
	}

	// Increment version
	currentVersion := baseModel.GetString("version")
	newVersion := h.incrementVersion(currentVersion)

	// Generate new model ID
	modelName := baseModel.GetString("name")
	newModelID := h.generateModelID(modelName+"_evolved", patterns)

	// Recompile with all patterns
	compiledModel := h.compilePatterns(patterns, req.Config)

	// Serialize
	modelData, err := json.Marshal(compiledModel)
	if err != nil {
		return apis.NewBadRequestError("Failed to serialize model", err)
	}

	modelHash := h.calculateHash(modelData)

	// Create new model record
	collection, err := h.app.Dao().FindCollectionByNameOrId("aev_models")
	if err != nil {
		return apis.NewBadRequestError("Collection not found", err)
	}

	record := models.NewRecord(collection)
	record.Set("model_id", newModelID)
	record.Set("name", modelName+"_evolved")
	record.Set("version", newVersion)
	record.Set("description", "Evolved from "+req.BaseModelID)
	record.Set("pattern_count", len(patterns))
	record.Set("size", len(modelData))
	record.Set("hash", modelHash)
	record.Set("status", "evolved")
	record.Set("config", req.Config)
	record.Set("pattern_ids", uniquePatternIDs)
	record.Set("parent_model_id", req.BaseModelID)

	if err := h.app.Dao().SaveRecord(record); err != nil {
		return apis.NewBadRequestError("Failed to save evolved model", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"model_id":        newModelID,
		"name":            modelName + "_evolved",
		"version":         newVersion,
		"parent_model_id": req.BaseModelID,
		"pattern_count":   len(patterns),
		"new_patterns":    len(req.NewPatterns),
		"size":            len(modelData),
		"hash":            modelHash,
		"evolved_at":      time.Now(),
		"status":          "evolved",
	})
}

// Download downloads a compiled model
func (h *ModelHandlers) Download(c echo.Context) error {
	modelID := c.PathParam("id")

	// Retrieve model
	record, err := h.app.Dao().FindFirstRecordByFilter(
		"aev_models",
		"model_id = {:modelID}",
		map[string]interface{}{"modelID": modelID},
	)
	if err != nil {
		return apis.NewNotFoundError("Model not found", err)
	}

	// Get pattern IDs
	patternIDs := record.GetStringSlice("pattern_ids")

	// Retrieve patterns
	patterns, err := h.getPatterns(patternIDs)
	if err != nil {
		return apis.NewBadRequestError("Failed to retrieve patterns", err)
	}

	// Get config
	var config map[string]interface{}
	if configData := record.Get("config"); configData != nil {
		config = configData.(map[string]interface{})
	}

	// Recompile model
	compiledModel := h.compilePatterns(patterns, config)

	// Serialize
	modelData, err := json.Marshal(compiledModel)
	if err != nil {
		return apis.NewBadRequestError("Failed to serialize model", err)
	}

	// Set headers for download
	c.Response().Header().Set("Content-Type", "application/json")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.json", modelID))

	return c.Blob(http.StatusOK, "application/json", modelData)
}

// GetMetadata retrieves model metadata
func (h *ModelHandlers) GetMetadata(c echo.Context) error {
	modelID := c.PathParam("id")

	// Retrieve model
	record, err := h.app.Dao().FindFirstRecordByFilter(
		"aev_models",
		"model_id = {:modelID}",
		map[string]interface{}{"modelID": modelID},
	)
	if err != nil {
		return apis.NewNotFoundError("Model not found", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"model_id":      record.GetString("model_id"),
		"name":          record.GetString("name"),
		"version":       record.GetString("version"),
		"description":   record.GetString("description"),
		"pattern_count": record.GetInt("pattern_count"),
		"size":          record.GetInt("size"),
		"hash":          record.GetString("hash"),
		"status":        record.GetString("status"),
		"config":        record.Get("config"),
		"pattern_ids":   record.GetStringSlice("pattern_ids"),
		"created":       record.GetDateTime("created"),
		"updated":       record.GetDateTime("updated"),
	})
}

// Helper methods

func (h *ModelHandlers) getPatterns(patternIDs []string) ([]map[string]interface{}, error) {
	patterns := []map[string]interface{}{}

	for _, patternID := range patternIDs {
		record, err := h.app.Dao().FindFirstRecordByFilter(
			"patterns",
			"pattern_id = {:patternID}",
			map[string]interface{}{"patternID": patternID},
		)
		if err != nil {
			continue // Skip missing patterns
		}

		pattern := map[string]interface{}{
			"pattern_id":  record.GetString("pattern_id"),
			"category":    record.GetString("category"),
			"subcategory": record.GetString("subcategory"),
			"confidence":  record.GetFloat("confidence"),
			"usage_count": record.GetInt("usage_count"),
			"data":        record.Get("data"),
		}
		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

func (h *ModelHandlers) compilePatterns(patterns []map[string]interface{}, config map[string]interface{}) map[string]interface{} {
	// Group patterns by category
	categorized := make(map[string][]map[string]interface{})
	for _, pattern := range patterns {
		category := pattern["category"].(string)
		categorized[category] = append(categorized[category], pattern)
	}

	// Build model structure
	compiledModel := map[string]interface{}{
		"version":        "1.0",
		"format":         "aevovop",
		"compiled_at":    time.Now(),
		"pattern_count":  len(patterns),
		"categories":     categorized,
		"config":         config,
		"capabilities": map[string]interface{}{
			"inference":  true,
			"streaming":  true,
			"explainable": true,
		},
	}

	return compiledModel
}

func (h *ModelHandlers) generateModelID(name string, patterns []map[string]interface{}) string {
	// Create deterministic ID from name and patterns
	data := fmt.Sprintf("%s-%d-%d", name, len(patterns), time.Now().Unix())
	hash := sha256.Sum256([]byte(data))
	return "model_" + hex.EncodeToString(hash[:16])
}

func (h *ModelHandlers) calculateHash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func (h *ModelHandlers) incrementVersion(version string) string {
	// Simple version increment (1.0.0 -> 1.1.0)
	// In production, use proper semantic versioning
	return version + ".1"
}

func (h *ModelHandlers) uniqueStrings(slice []string) []string {
	keys := make(map[string]bool)
	unique := []string{}
	for _, entry := range slice {
		if _, exists := keys[entry]; !exists {
			keys[entry] = true
			unique = append(unique, entry)
		}
	}
	return unique
}
