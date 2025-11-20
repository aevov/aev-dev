package handlers

import (
	"net/http"

	"github.com/aevov/aevovop/internal/network"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// NetworkHandlers contains all network-related HTTP handlers
type NetworkHandlers struct {
	coordinator *network.Coordinator
}

// NewNetworkHandlers creates new network handlers
func NewNetworkHandlers(app *pocketbase.PocketBase) *NetworkHandlers {
	return &NetworkHandlers{
		coordinator: network.NewCoordinator(app),
	}
}

// RegisterNode handles node registration requests
func (h *NetworkHandlers) RegisterNode(c echo.Context) error {
	var req network.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	node, err := h.coordinator.GetRegistry().Register(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to register node", err)
	}

	return c.JSON(http.StatusCreated, node)
}

// NodeHeartbeat handles node heartbeat requests
func (h *NetworkHandlers) NodeHeartbeat(c echo.Context) error {
	var req network.HeartbeatRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	response, err := h.coordinator.GetRegistry().Heartbeat(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Heartbeat failed", err)
	}

	return c.JSON(http.StatusOK, response)
}

// ListNodes lists all nodes
func (h *NetworkHandlers) ListNodes(c echo.Context) error {
	filter := c.QueryParam("filter")
	if filter == "" {
		filter = "" // List all
	}

	limit := 100 // Default limit

	nodes, err := h.coordinator.GetRegistry().ListNodes(c.Request().Context(), filter, limit)
	if err != nil {
		return apis.NewBadRequestError("Failed to list nodes", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"nodes": nodes,
		"total": len(nodes),
	})
}

// GetNetworkHealth returns network health status
func (h *NetworkHandlers) GetNetworkHealth(c echo.Context) error {
	health, err := h.coordinator.GetRegistry().GetNetworkHealth(c.Request().Context())
	if err != nil {
		return apis.NewBadRequestError("Failed to get network health", err)
	}

	return c.JSON(http.StatusOK, health)
}

// GetCoordinator returns the coordinator instance
func (h *NetworkHandlers) GetCoordinator() *network.Coordinator {
	return h.coordinator
}
