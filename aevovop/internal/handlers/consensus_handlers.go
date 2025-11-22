package handlers

import (
	"fmt"
	"net/http"

	"github.com/aevov/aevovop/internal/consensus"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// ConsensusHandlers contains all consensus-related HTTP handlers
type ConsensusHandlers struct {
	engine *consensus.Engine
}

// NewConsensusHandlers creates new consensus handlers
func NewConsensusHandlers(app *pocketbase.PocketBase) *ConsensusHandlers {
	config := consensus.DefaultConfig()
	engine := consensus.NewEngine(app, config)

	return &ConsensusHandlers{
		engine: engine,
	}
}

// InitiateConsensus handles consensus initiation requests
func (h *ConsensusHandlers) InitiateConsensus(c echo.Context) error {
	var req consensus.InitiateRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Get initiator from auth context if not specified
	if req.InitiatedBy == "" {
		userID, err := h.getUserIDFromContext(c)
		if err == nil {
			req.InitiatedBy = userID
		} else {
			req.InitiatedBy = "system"
		}
	}

	round, err := h.engine.Initiate(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to initiate consensus", err)
	}

	return c.JSON(http.StatusOK, round)
}

// GetConsensusRound retrieves a consensus round
func (h *ConsensusHandlers) GetConsensusRound(c echo.Context) error {
	roundID := c.PathParam("id")

	round, err := h.engine.GetRound(c.Request().Context(), roundID)
	if err != nil {
		return apis.NewNotFoundError("Round not found", err)
	}

	return c.JSON(http.StatusOK, round)
}

// SubmitVote handles vote submission
func (h *ConsensusHandlers) SubmitVote(c echo.Context) error {
	var req consensus.VoteRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Get validator ID from auth context
	validatorID, err := h.getValidatorIDFromContext(c)
	if err != nil {
		return apis.NewUnauthorizedError("Authentication required", err)
	}

	vote, err := h.engine.SubmitVote(c.Request().Context(), &req, validatorID)
	if err != nil {
		return apis.NewBadRequestError("Failed to submit vote", err)
	}

	return c.JSON(http.StatusOK, vote)
}

// getValidatorIDFromContext extracts the validator ID from the request context
func (h *ConsensusHandlers) getValidatorIDFromContext(c echo.Context) (string, error) {
	// Try to get from PocketBase auth record
	authRecord, _ := c.Get(apis.ContextAuthRecordKey).(*apis.RequestInfo)
	if authRecord != nil && authRecord.AuthRecord != nil {
		// Use the authenticated user's ID as validator ID
		return authRecord.AuthRecord.Id, nil
	}

	// Fallback: try custom header for API keys or node authentication
	validatorID := c.Request().Header.Get("X-Validator-ID")
	if validatorID != "" {
		return validatorID, nil
	}

	// Fallback: try API key from header
	apiKey := c.Request().Header.Get("X-API-Key")
	if apiKey != "" {
		// In production, validate API key and map to validator ID
		return "validator_" + apiKey[:8], nil
	}

	return "", fmt.Errorf("no authentication found")
}

// getUserIDFromContext extracts the user ID from the request context
func (h *ConsensusHandlers) getUserIDFromContext(c echo.Context) (string, error) {
	authRecord, _ := c.Get(apis.ContextAuthRecordKey).(*apis.RequestInfo)
	if authRecord != nil && authRecord.AuthRecord != nil {
		return authRecord.AuthRecord.Id, nil
	}
	return "", fmt.Errorf("not authenticated")
}
