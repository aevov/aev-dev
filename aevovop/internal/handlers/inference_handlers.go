package handlers

import (
	"net/http"

	"github.com/aevov/aevovop/internal/inference"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// InferenceHandlers contains all inference-related HTTP handlers
type InferenceHandlers struct {
	engine *inference.Engine
}

// NewInferenceHandlers creates new inference handlers
func NewInferenceHandlers(app *pocketbase.PocketBase) *InferenceHandlers {
	return &InferenceHandlers{
		engine: inference.NewEngine(app),
	}
}

// Execute handles inference execution requests
func (h *InferenceHandlers) Execute(c echo.Context) error {
	var req inference.InferenceRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if req.Query == "" {
		return apis.NewBadRequestError("Query is required", nil)
	}

	response, err := h.engine.Execute(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Inference execution failed", err)
	}

	return c.JSON(http.StatusOK, response)
}

// Stream handles streaming inference requests
func (h *InferenceHandlers) Stream(c echo.Context) error {
	// TODO: Implement streaming using Server-Sent Events (SSE)
	return apis.NewBadRequestError("Streaming not yet implemented", nil)
}

// GetSession retrieves an inference session by ID
func (h *InferenceHandlers) GetSession(c echo.Context) error {
	sessionID := c.PathParam("id")

	record, err := h.engine.GetApp().Dao().FindFirstRecordByFilter(
		"inference_sessions",
		"session_id = {:sessionID}",
		map[string]interface{}{"sessionID": sessionID},
	)

	if err != nil {
		return apis.NewNotFoundError("Session not found", err)
	}

	return c.JSON(http.StatusOK, record)
}

// GetReasoning retrieves the reasoning trace for a session
func (h *InferenceHandlers) GetReasoning(c echo.Context) error {
	sessionID := c.PathParam("id")

	record, err := h.engine.GetApp().Dao().FindFirstRecordByFilter(
		"inference_sessions",
		"session_id = {:sessionID}",
		map[string]interface{}{"sessionID": sessionID},
	)

	if err != nil {
		return apis.NewNotFoundError("Session not found", err)
	}

	reasoning := record.GetString("reasoning_trace")

	return c.JSON(http.StatusOK, map[string]interface{}{
		"session_id":      sessionID,
		"reasoning_trace": reasoning,
	})
}
