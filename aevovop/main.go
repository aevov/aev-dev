package main

import (
	"log"

	"github.com/aevov/aevovop/internal/server"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
)

func main() {
	app := pocketbase.New()

	// The local chain node backs the block-explorer API. It is built once and
	// started with the server; a node that cannot listen degrades to a genesis
	// chain rather than taking the wallet API down with it.
	chainService, chainErr := server.NewChainService()
	if chainErr != nil {
		log.Printf("aevqoin chain service unavailable: %v (explorer disabled)", chainErr)
	}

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

	// Start the local node and register the block-explorer read API.
	if chainService != nil {
		app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
			if err := chainService.Start(); err != nil {
				log.Printf("aevqoin node did not start: %v (explorer reads genesis)", err)
			}
			return server.RegisterExplorerRoutes(e, chainService.Node())
		})
		app.OnTerminate().Add(func(e *core.TerminateEvent) error {
			return chainService.Stop()
		})
	}

	// Load migrations
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: true,
	})

	// Register custom routes
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		return server.RegisterCustomRoutes(app, e)
	})

	// Start the application
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}