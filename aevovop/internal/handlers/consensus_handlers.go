package handlers

import (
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

	// TODO: Get validator ID from auth context
	validatorID := c.Request().Header.Get("X-Validator-ID")
	if validatorID == "" {
		return apis.NewBadRequestError("Validator ID required", nil)
	}

	vote, err := h.engine.SubmitVote(c.Request().Context(), &req, validatorID)
	if err != nil {
		return apis.NewBadRequestError("Failed to submit vote", err)
	}

	return c.JSON(http.StatusOK, vote)
}
