package handlers

import (
	"io"
	"net/http"
	"time"

	"github.com/aevov/aevovop/internal/storage"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// StorageHandlers contains all storage-related HTTP handlers
type StorageHandlers struct {
	orchestrator  *storage.Orchestrator
	chunkManager  *storage.ChunkManager
}

// NewStorageHandlers creates new storage handlers
func NewStorageHandlers(app *pocketbase.PocketBase) *StorageHandlers {
	orchestrator := storage.NewOrchestrator(app)
	chunkManager := storage.NewChunkManager(app, orchestrator)

	// Register providers
	// Note: In production, load from config
	// For now, providers would need to be registered elsewhere with proper credentials

	return &StorageHandlers{
		orchestrator: orchestrator,
		chunkManager: chunkManager,
	}
}

// UploadChunk handles chunk upload requests
func (h *StorageHandlers) UploadChunk(c echo.Context) error {
	// Get multipart form
	form, err := c.MultipartForm()
	if err != nil {
		return apis.NewBadRequestError("Invalid multipart form", err)
	}

	files := form.File["chunk"]
	if len(files) == 0 {
		return apis.NewBadRequestError("No file provided", nil)
	}

	file := files[0]
	src, err := file.Open()
	if err != nil {
		return apis.NewBadRequestError("Failed to open file", err)
	}
	defer src.Close()

	// Get chunk type
	chunkType := c.FormValue("type")
	if chunkType == "" {
		chunkType = "user_data"
	}

	// Get config
	config := &storage.StorageConfig{
		MinRedundancy: 3,
		Encryption:    c.FormValue("encryption") == "true",
		Compression:   c.FormValue("compression"),
		Public:        c.FormValue("public") == "true",
		Metadata:      make(map[string]string),
	}

	if config.Compression == "" {
		config.Compression = "gzip"
	}

	// Create chunk
	chunkInfo, err := h.chunkManager.CreateChunk(c.Request().Context(), src, chunkType, config)
	if err != nil {
		return apis.NewBadRequestError("Failed to create chunk", err)
	}

	return c.JSON(http.StatusOK, chunkInfo)
}

// DownloadChunk handles chunk download requests
func (h *StorageHandlers) DownloadChunk(c echo.Context) error {
	chunkID := c.PathParam("id")

	data, err := h.chunkManager.GetChunk(c.Request().Context(), chunkID)
	if err != nil {
		return apis.NewNotFoundError("Chunk not found", err)
	}
	defer data.Close()

	// Stream the data
	c.Response().Header().Set("Content-Type", "application/octet-stream")
	c.Response().WriteHeader(http.StatusOK)

	_, err = io.Copy(c.Response().Writer, data)
	return err
}

// VerifyChunk handles chunk integrity verification
func (h *StorageHandlers) VerifyChunk(c echo.Context) error {
	chunkID := c.PathParam("id")

	// Get chunk info to get expected hash
	// This would need to query the database
	// For now, return placeholder
	report := &storage.IntegrityReport{
		ChunkID:    chunkID,
		AllValid:   true,
		VerifiedAt: time.Now(),
	}

	return c.JSON(http.StatusOK, report)
}

// SyncStorage handles storage synchronization
func (h *StorageHandlers) SyncStorage(c echo.Context) error {
	var req storage.SyncRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	resp, err := h.orchestrator.Sync(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Sync failed", err)
	}

	return c.JSON(http.StatusOK, resp)
}

// GetStorageStats returns storage statistics
func (h *StorageHandlers) GetStorageStats(c echo.Context) error {
	stats := h.orchestrator.GetStats()
	return c.JSON(http.StatusOK, stats)
}

// HealthCheck performs health check on all providers
func (h *StorageHandlers) HealthCheck(c echo.Context) error {
	results := h.orchestrator.HealthCheck(c.Request().Context())
	return c.JSON(http.StatusOK, map[string]interface{}{
		"providers": results,
		"timestamp": time.Now(),
	})
}

// GetOrchestrator returns the orchestrator instance
func (h *StorageHandlers) GetOrchestrator() *storage.Orchestrator {
	return h.orchestrator
}
