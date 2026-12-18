package server

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v5"
)

// AEVQOIN_API_TOKEN holds the bearer token that gates the spend-capable
// endpoints when it is non-empty. An unset or empty value leaves the gate off,
// which keeps local development and the test suite unaffected.
const apiTokenEnv = "AEVQOIN_API_TOKEN"

// gatedPrefixes are route paths (as echo matches them, group prefix included)
// that require the bearer token. GET reads under /rewards and /stakes stay
// public; the method check below carries that rule.
var gatedPrefixes = []string{
	"/api/aevovop/wallets/custodial",
	"/api/aevovop/wallets/send",
	"/api/aevovop/wallets/transfer",
	"/api/aevovop/wallets/create",
	"/api/aevovop/wallets/dev",
	"/api/aevovop/rewards",
	"/api/aevovop/stakes",
	"/api/aevovop/validators",
}

// tokenGate rejects requests to the gated prefixes whose Authorization header
// does not carry "Bearer <AEVQOIN_API_TOKEN>". The comparison is constant-time.
func tokenGate() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			token := os.Getenv(apiTokenEnv)
			if token == "" {
				return next(c)
			}
			path := c.Path()
			gated := false
			for _, p := range gatedPrefixes {
				if strings.HasPrefix(path, p) {
					gated = true
					break
				}
			}
			if !gated {
				return next(c)
			}
			if strings.HasPrefix(path, "/api/aevovop/rewards") ||
				strings.HasPrefix(path, "/api/aevovop/stakes") {
				if c.Request().Method == http.MethodGet {
					return next(c)
				}
			}
			const bearer = "Bearer "
			auth := c.Request().Header.Get("Authorization")
			if len(auth) <= len(bearer) || !strings.EqualFold(auth[:len(bearer)], bearer) ||
				subtle.ConstantTimeCompare([]byte(auth[len(bearer):]), []byte(token)) != 1 {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid API token")
			}
			return next(c)
		}
	}
}