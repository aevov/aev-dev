package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aevov/aevovop/internal/handlers"
	"github.com/aevov/aevovop/internal/validatorstore"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// bootstrapRouteApp creates a PocketBase app on a temporary data directory and
// applies every registered migration, so validator_keys and the stakes and
// network collections exist as the running node leaves them.
func bootstrapRouteApp(t *testing.T) *pocketbase.PocketBase {
	t.Helper()
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		DefaultDev:      false,
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	runner, err := migrate.NewRunner(app.DB(), pbmigrations.AppMigrations)
	if err != nil {
		t.Fatalf("new migration runner: %v", err)
	}
	if _, err := runner.Up(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return app
}

// postRegister sends one registration over HTTP to the served route, with the
// bearer header when bearer is non-empty. It returns the status and the body.
func postRegister(t *testing.T, url, bearer string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(`{"endpoint":""}`))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the response: %v", err)
	}
	return resp.StatusCode, string(body)
}

// TestValidatorRegisterRouteIsTokenGated grades the route the deployment
// registers under the token gate. With AEVQOIN_API_TOKEN set, a registration
// without a token and one with the wrong token are refused before the handler
// runs, so no keystore file is written; the right token is accepted and writes
// exactly one. The keystore directory count is the read that fails when the gate
// stops covering this prefix.
func TestValidatorRegisterRouteIsTokenGated(t *testing.T) {
	app := bootstrapRouteApp(t)
	dir := filepath.Join(t.TempDir(), "validators")
	keys, err := validatorstore.NewStore(dir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	vh, err := handlers.NewValidatorHandlers(app, keys)
	if err != nil {
		t.Fatalf("validator handlers: %v", err)
	}

	e := echo.New()
	api := e.Group("/api/aevovop")
	api.Use(tokenGate())
	api.POST("/validators/register", vh.Register)
	srv := httptest.NewServer(e)
	defer srv.Close()

	t.Setenv(apiTokenEnv, "route-gate-token")
	url := srv.URL + "/api/aevovop/validators/register"

	if code, body := postRegister(t, url, ""); code != http.StatusUnauthorized {
		t.Fatalf("a registration with no token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}
	if code, body := postRegister(t, url, "wrong-token"); code != http.StatusUnauthorized {
		t.Fatalf("a registration with the wrong token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read the keystore directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("a refused registration wrote %d keystore files", len(entries))
	}

	code, body := postRegister(t, url, "route-gate-token")
	if code != http.StatusCreated {
		t.Fatalf("a registration with the right token returned %d, want %d: %s", code, http.StatusCreated, body)
	}
	var out map[string]interface{}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if id, _ := out["validator_id"].(string); id == "" {
		t.Fatalf("the response carries no validator id: %s", body)
	}
	entries, err = os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read the keystore directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("the accepted registration wrote %d keystore files, want 1", len(entries))
	}
	if strings.Contains(body, "route-gate-token") {
		t.Fatalf("the response carries the API token")
	}
}
