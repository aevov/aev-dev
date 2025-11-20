package main

import (
	"log"

	"github.com/aevov/aevovop/internal/handlers"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
)

func main() {
	app := pocketbase.New()

	// Custom branding
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		// Override PocketBase branding with AevovOP
		e.Router.GET("/api/health", func(c echo.Context) error {
			return c.JSON(200, map[string]interface{}{
				"status":  "healthy",
				"version": "2.0.0",
				"name":    "AevovOP - Aevov Optimized Platform",
			})
		})

		return nil
	})

	// Load migrations
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: true,
	})

	// Register custom routes
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		return registerCustomRoutes(app, e)
	})

	// Start the application
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func registerCustomRoutes(app *pocketbase.PocketBase, e *core.ServeEvent) error {
	// Initialize handlers
	patternHandlers := handlers.NewPatternHandlers(app)
	inferenceHandlers := handlers.NewInferenceHandlers(app)
	storageHandlers := handlers.NewStorageHandlers(app)
	consensusHandlers := handlers.NewConsensusHandlers(app)
	networkHandlers := handlers.NewNetworkHandlers(app)

	// API group for custom AevovOP endpoints
	api := e.Router.Group("/api/aevovop")

	// Pattern endpoints
	api.POST("/patterns/extract", patternHandlers.Extract)
	api.POST("/patterns/validate", patternHandlers.Validate)
	api.POST("/patterns/compress", patternHandlers.Compress)
	api.GET("/patterns/search", patternHandlers.Search)

	// Inference endpoints
	api.POST("/inference/execute", inferenceHandlers.Execute)
	api.POST("/inference/stream", inferenceHandlers.Stream)
	api.GET("/inference/sessions/:id", inferenceHandlers.GetSession)
	api.GET("/inference/sessions/:id/reasoning", inferenceHandlers.GetReasoning)

	// Model endpoints (TODO: implement handlers)
	api.POST("/models/compile", notImplementedHandler)
	api.POST("/models/evolve", notImplementedHandler)
	api.GET("/models/:id/download", notImplementedHandler)
	api.GET("/models/:id/metadata", notImplementedHandler)

	// Consensus endpoints
	api.POST("/consensus/initiate", consensusHandlers.InitiateConsensus)
	api.GET("/consensus/rounds/:id", consensusHandlers.GetConsensusRound)
	api.POST("/consensus/vote", consensusHandlers.SubmitVote)

	// Storage endpoints
	api.POST("/storage/chunks/upload", storageHandlers.UploadChunk)
	api.GET("/storage/chunks/:id/download", storageHandlers.DownloadChunk)
	api.GET("/storage/chunks/:id/verify", storageHandlers.VerifyChunk)
	api.POST("/storage/sync", storageHandlers.SyncStorage)
	api.GET("/storage/stats", storageHandlers.GetStorageStats)
	api.GET("/storage/health", storageHandlers.HealthCheck)

	// Network endpoints
	api.POST("/network/nodes/register", networkHandlers.RegisterNode)
	api.POST("/network/nodes/heartbeat", networkHandlers.NodeHeartbeat)
	api.GET("/network/nodes", networkHandlers.ListNodes)
	api.GET("/network/health", networkHandlers.GetNetworkHealth)

	// Reward endpoints (TODO: implement handlers)
	api.GET("/rewards/balance/:nodeID", notImplementedHandler)
	api.GET("/rewards/history/:nodeID", notImplementedHandler)
	api.POST("/rewards/claim", notImplementedHandler)

	// Analytics endpoints (TODO: implement handlers)
	api.GET("/analytics/metrics", notImplementedHandler)
	api.GET("/analytics/dashboard", notImplementedHandler)
	api.POST("/analytics/query", notImplementedHandler)

	return nil
}

// notImplementedHandler returns a not implemented error
func notImplementedHandler(c echo.Context) error {
	return c.JSON(501, map[string]interface{}{
		"error": "Not implemented yet",
		"message": "This endpoint will be implemented in future releases",
	})
}
