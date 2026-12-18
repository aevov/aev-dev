package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

// newGateTestServer mirrors the two route groups of RegisterCustomRoutes and
// RegisterExplorerRoutes: the gated /api/aevovop group and the chain reads,
// which carry no gate.
func newGateTestServer() *echo.Echo {
	e := echo.New()
	api := e.Group("/api/aevovop")
	api.Use(tokenGate())
	api.POST("/wallets/send", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.POST("/wallets/create", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.GET("/wallets/:address/balance", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.POST("/rewards/calculate", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.GET("/rewards/history/:nodeID", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.POST("/stakes/create", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	api.GET("/stakes/:id", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	chain := e.Group("/api/aevovop")
	chain.GET("/chain/tip", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	return e
}

func do(e *echo.Echo, method, path, auth string) int {
	req := httptest.NewRequest(method, path, strings.NewReader("{}"))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec.Code
}

func TestTokenGateOffWhenEnvUnset(t *testing.T) {
	t.Setenv(apiTokenEnv, "")
	e := newGateTestServer()
	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", ""); code != http.StatusOK {
		t.Fatalf("gate off: POST wallets/send without token = %d, want 200", code)
	}
}

func TestTokenGateRejectsMissingAndWrongToken(t *testing.T) {
	t.Setenv(apiTokenEnv, "secret-token")
	e := newGateTestServer()

	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", ""); code != http.StatusUnauthorized {
		t.Fatalf("POST wallets/send without header = %d, want 401", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", "Bearer wrong-token"); code != http.StatusUnauthorized {
		t.Fatalf("POST wallets/send with wrong token = %d, want 401", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", "secret-token"); code != http.StatusUnauthorized {
		t.Fatalf("POST wallets/send with bare token (no Bearer scheme) = %d, want 401", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/wallets/create", ""); code != http.StatusUnauthorized {
		t.Fatalf("POST wallets/create without header = %d, want 401", code)
	}
}

func TestTokenGateAcceptsCorrectToken(t *testing.T) {
	t.Setenv(apiTokenEnv, "secret-token")
	e := newGateTestServer()

	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", "Bearer secret-token"); code != http.StatusOK {
		t.Fatalf("POST wallets/send with correct token = %d, want 200", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/wallets/send", "bearer secret-token"); code != http.StatusOK {
		t.Fatalf("POST wallets/send with lowercase scheme = %d, want 200", code)
	}
}

func TestTokenGateLeavesReadsAndChainPublic(t *testing.T) {
	t.Setenv(apiTokenEnv, "secret-token")
	e := newGateTestServer()

	if code := do(e, http.MethodGet, "/api/aevovop/wallets/AEVabc/balance", ""); code != http.StatusOK {
		t.Fatalf("GET balance without token = %d, want 200", code)
	}
	if code := do(e, http.MethodGet, "/api/aevovop/rewards/history/node1", ""); code != http.StatusOK {
		t.Fatalf("GET rewards history without token = %d, want 200", code)
	}
	if code := do(e, http.MethodGet, "/api/aevovop/stakes/stake1", ""); code != http.StatusOK {
		t.Fatalf("GET stake without token = %d, want 200", code)
	}
	if code := do(e, http.MethodGet, "/api/aevovop/chain/tip", ""); code != http.StatusOK {
		t.Fatalf("GET chain tip without token = %d, want 200", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/rewards/calculate", ""); code != http.StatusUnauthorized {
		t.Fatalf("POST rewards/calculate without token = %d, want 401", code)
	}
	if code := do(e, http.MethodPost, "/api/aevovop/stakes/create", ""); code != http.StatusUnauthorized {
		t.Fatalf("POST stakes/create without token = %d, want 401", code)
	}
}