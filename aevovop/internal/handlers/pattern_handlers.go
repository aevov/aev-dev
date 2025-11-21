package handlers

import (
	"net/http"

	"github.com/aevov/aevovop/internal/pattern"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// PatternHandlers contains all pattern-related HTTP handlers
type PatternHandlers struct {
	extractor  *pattern.Extractor
	validator  *pattern.Validator
	compressor *pattern.Compressor
	searcher   *pattern.Searcher
}

// NewPatternHandlers creates new pattern handlers
func NewPatternHandlers(app *pocketbase.PocketBase) *PatternHandlers {
	return &PatternHandlers{
		extractor:  pattern.NewExtractor(app),
		validator:  pattern.NewValidator(app),
		compressor: pattern.NewCompressor(app),
		searcher:   pattern.NewSearcher(app),
	}
}

// Extract handles pattern extraction requests
func (h *PatternHandlers) Extract(c echo.Context) error {
	var req pattern.ExtractionRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Default strategy if not provided
	if req.Strategy == "" {
		req.Strategy = "hybrid"
	}

	response, err := h.extractor.Extract(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Extraction failed", err)
	}

	return c.JSON(http.StatusOK, response)
}

// Validate handles pattern validation requests
func (h *PatternHandlers) Validate(c echo.Context) error {
	var req pattern.ValidationRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	response, err := h.validator.Validate(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Validation failed", err)
	}

	return c.JSON(http.StatusOK, response)
}

// Compress handles pattern compression requests
func (h *PatternHandlers) Compress(c echo.Context) error {
	var req pattern.CompressionRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Default algorithm if not provided
	if req.Algorithm == "" {
		req.Algorithm = "gzip"
	}

	response, err := h.compressor.Compress(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Compression failed", err)
	}

	return c.JSON(http.StatusOK, response)
}

// Search handles pattern search requests
func (h *PatternHandlers) Search(c echo.Context) error {
	req := &pattern.SearchRequest{
		Query:         c.QueryParam("q"),
		Category:      c.QueryParam("category"),
		MinConfidence: 0,
		Limit:         50,
		Offset:        0,
	}

	response, err := h.searcher.Search(c.Request().Context(), req)
	if err != nil {
		return apis.NewBadRequestError("Search failed", err)
	}

	return c.JSON(http.StatusOK, response)
}
