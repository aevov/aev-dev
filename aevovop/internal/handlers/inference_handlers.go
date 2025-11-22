package handlers

import (
	"encoding/json"
	"fmt"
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

// Stream handles streaming inference requests using Server-Sent Events (SSE)
func (h *InferenceHandlers) Stream(c echo.Context) error {
	var req inference.InferenceRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if req.Query == "" {
		return apis.NewBadRequestError("Query is required", nil)
	}

	// Set headers for SSE
	c.Response().Header().Set("Content-Type", "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().Header().Set("X-Accel-Buffering", "no")

	// Get response writer and flusher
	w := c.Response()
	flusher, ok := w.(http.Flusher)
	if !ok {
		return apis.NewBadRequestError("Streaming not supported", nil)
	}

	// Execute inference with streaming
	ctx := c.Request().Context()

	// Send initial event
	sendSSE(w, flusher, "status", map[string]interface{}{
		"message": "Starting inference...",
	})

	// Execute inference
	response, err := h.engine.Execute(ctx, &req)
	if err != nil {
		sendSSE(w, flusher, "error", map[string]interface{}{
			"error": err.Error(),
		})
		return nil
	}

	// Stream reasoning steps
	if response.ReasoningTrace != nil && len(response.ReasoningTrace.Steps) > 0 {
		for i, step := range response.ReasoningTrace.Steps {
			sendSSE(w, flusher, "reasoning", map[string]interface{}{
				"step":        i + 1,
				"total":       len(response.ReasoningTrace.Steps),
				"description": step.Description,
				"confidence":  step.Confidence,
			})
		}
	}

	// Stream the final response in chunks
	responseText := response.Response
	chunkSize := 50 // characters per chunk
	for i := 0; i < len(responseText); i += chunkSize {
		end := i + chunkSize
		if end > len(responseText) {
			end = len(responseText)
		}
		chunk := responseText[i:end]

		sendSSE(w, flusher, "chunk", map[string]interface{}{
			"text":     chunk,
			"progress": float64(end) / float64(len(responseText)),
		})
	}

	// Send completion event
	sendSSE(w, flusher, "complete", map[string]interface{}{
		"session_id":      response.SessionID,
		"matched_patterns": response.MatchedPatterns,
		"confidence":      response.Confidence,
		"execution_time":  response.ExecutionTimeMs,
	})

	return nil
}

// sendSSE sends a Server-Sent Event
func sendSSE(w http.ResponseWriter, flusher http.Flusher, event string, data interface{}) {
	dataJSON, _ := json.Marshal(data)
	fmt.Fprintf(w, "event: %s\n", event)
	fmt.Fprintf(w, "data: %s\n\n", string(dataJSON))
	flusher.Flush()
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
