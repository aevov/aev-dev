package main

import (
	"log"
	"os"

	"github.com/aevov/aevovop/internal/chainstore"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/server"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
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

	// Serve the web wallet and block explorer from pb_public at the site root.
	// PocketBase v0.22 only mounts the admin UI and the /api group, so a root
	// "/*" handler is registered here; the /api and /_ routes are more specific
	// and still win. indexFallback forwards a missing file to index.html. When
	// pb_public is absent the node degrades to API-only rather than failing.
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		if _, err := os.Stat("pb_public"); err != nil {
			log.Printf("aevqoin: pb_public not found (%v); web UI disabled", err)
			return nil
		}
		e.Router.GET("/*", apis.StaticDirectoryHandler(os.DirFS("pb_public"), true))
		return nil
	})

	// Start the local node and register the block-explorer read API.
	if chainService != nil {
		app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
			// Persist the chain to the SQLite database on the deployment
			// volume so block history survives a restart or redeploy. The
			// store replays persisted blocks into the in-memory chain and
			// writes every new block ahead of the memory update. Migrations
			// have already run by this hook (apis.Serve applies them before
			// OnBeforeServe), so the chain_blocks collection exists. A store
			// that fails to load or write leaves the chain in-memory; the
			// node still runs.
			store := chainstore.NewPocketBaseStore(app)
			if err := chainService.UseChainStore(store); err != nil {
				log.Printf("aevqoin chain persistence unavailable: %v (chain stays in-memory)", err)
			}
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

	// Register custom routes. When the chain service is available, its node
	// receives confirmed wallet transfers for block inclusion; without it the
	// wallet API runs ledger-only.
	var chainNode *p2p.Node
	if chainService != nil {
		chainNode = chainService.Node()
	}
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		return server.RegisterCustomRoutes(app, e, chainNode)
	})

	// Start the application
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}