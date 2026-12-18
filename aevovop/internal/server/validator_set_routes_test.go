package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/models"
)

// transferRouteServer serves one app's routes through RegisterCustomRoutes, the
// same call main.go makes, with a nil keystore store. That is the deployment shape
// this unit grades: the transfer endpoints are registered on a node that does not
// vote, because holding the eligible set does not require holding a key.
func transferRouteServer(t *testing.T, app *pocketbase.PocketBase) *httptest.Server {
	t.Helper()

	e := echo.New()
	if err := RegisterCustomRoutes(app, &core.ServeEvent{App: app, Router: e}, nil, nil); err != nil {
		t.Fatalf("register the custom routes: %v", err)
	}
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)
	return srv
}

// transferRequest sends one request with the bearer header when bearer is non-empty
// and returns the status and the body.
func transferRequest(t *testing.T, method, url, bearer, body string) (int, string) {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("build the %s request: %v", method, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the response: %v", err)
	}
	return resp.StatusCode, string(raw)
}

// eligibleValidatorIDs returns the validator ids a registry admits.
func eligibleValidatorIDs(t *testing.T, registry *validators.Registry) []string {
	t.Helper()

	eligible, err := registry.Eligible(context.Background())
	if err != nil {
		t.Fatalf("reading the eligible set: %v", err)
	}
	ids := make([]string, 0, len(eligible))
	for _, v := range eligible {
		ids = append(ids, v.ID)
	}
	return ids
}

// writeTransferStake gives one validator an active stake at the staking minimum,
// which is what makes it eligible for the export to carry.
func writeTransferStake(t *testing.T, app *pocketbase.PocketBase, registry *validators.Registry, nodeID, wallet string) {
	t.Helper()

	collection, err := app.Dao().FindCollectionByNameOrId(validators.StakesCollection)
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("stake_id", "stake_transfer_"+nodeID)
	record.Set("node_id", nodeID)
	record.Set("wallet_address", wallet)
	record.Set("amount", registry.MinimumStake())
	record.Set("currency", "AQ")
	record.Set("started_at", time.Now())
	record.Set("locked_until", time.Now().AddDate(0, 0, 30))
	record.Set("slashed", false)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write stake: %v", err)
	}
}

// TestValidatorSetTransferEndpointsAreTokenGated grades the two routes the
// deployment registers under the token gate. With AEVQOIN_API_TOKEN set, the export
// read and the import write both refuse a request with no token and one with the
// wrong token, before the handler runs. With the right token the export answers and
// its payload imports onto a second machine, which then admits the same validator
// ids in the same order.
//
// The target machine's keystore directory is the read that fails when an import
// writes a key: it holds no file afterwards, because a payload carries public
// material only.
func TestValidatorSetTransferEndpointsAreTokenGated(t *testing.T) {
	ctx := context.Background()

	sourceApp := bootstrapRouteApp(t)
	sourceRegistry := validators.NewRegistry(sourceApp)
	sourceKeys := t.TempDir()

	keystores := make([]*walletstore.KeyStore, 0, 3)
	for i := 0; i < 3; i++ {
		ks, err := walletstore.Generate()
		if err != nil {
			t.Fatalf("keygen: %v", err)
		}
		keystores = append(keystores, ks)

		id := validatorstore.ValidatorID(ks.PublicKey)
		store, err := validatorstore.NewStore(filepath.Join(sourceKeys, id))
		if err != nil {
			t.Fatalf("keystore store: %v", err)
		}
		if err := store.Save(id, ks); err != nil {
			t.Fatalf("save keystore: %v", err)
		}

		v, err := sourceRegistry.Create(ctx, validators.Validator{
			ID:            id,
			PublicKey:     ks.PublicKey,
			WalletAddress: ks.Address,
			NodeID:        id,
		})
		if err != nil {
			t.Fatalf("register validator: %v", err)
		}
		if err := sourceRegistry.EnsureNetworkNode(ctx, v, ""); err != nil {
			t.Fatalf("ensure network node: %v", err)
		}
		writeTransferStake(t, sourceApp, sourceRegistry, v.NodeID, v.WalletAddress)
	}

	targetApp := bootstrapRouteApp(t)
	targetRegistry := validators.NewRegistry(targetApp)
	targetKeys := filepath.Join(t.TempDir(), "validators")
	if _, err := validatorstore.NewStore(targetKeys); err != nil {
		t.Fatalf("target keystore store: %v", err)
	}

	sourceSrv := transferRouteServer(t, sourceApp)
	targetSrv := transferRouteServer(t, targetApp)

	t.Setenv(apiTokenEnv, "set-transfer-token")

	exportURL := sourceSrv.URL + "/api/aevovop/validators/export"
	importURL := targetSrv.URL + "/api/aevovop/validators/import"

	if code, body := transferRequest(t, http.MethodGet, exportURL, "", ""); code != http.StatusUnauthorized {
		t.Fatalf("an export with no token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}
	if code, body := transferRequest(t, http.MethodGet, exportURL, "wrong-token", ""); code != http.StatusUnauthorized {
		t.Fatalf("an export with the wrong token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}
	if code, body := transferRequest(t, http.MethodPost, importURL, "", `{"validators":[]}`); code != http.StatusUnauthorized {
		t.Fatalf("an import with no token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}
	if code, body := transferRequest(t, http.MethodPost, importURL, "wrong-token", `{"validators":[]}`); code != http.StatusUnauthorized {
		t.Fatalf("an import with the wrong token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}

	code, body := transferRequest(t, http.MethodGet, exportURL, "set-transfer-token", "")
	if code != http.StatusOK {
		t.Fatalf("an export with the right token returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var exported validators.PublicValidatorSet
	if err := json.Unmarshal([]byte(body), &exported); err != nil {
		t.Fatalf("decode the export: %v", err)
	}
	if len(exported.Validators) != 3 {
		t.Fatalf("the export carries %d validators, want 3", len(exported.Validators))
	}
	for _, ks := range keystores {
		if strings.Contains(body, ks.SecretKey) {
			t.Fatalf("the export carries a validator secret key")
		}
	}

	payload, err := json.Marshal(exported)
	if err != nil {
		t.Fatalf("encode the payload: %v", err)
	}
	code, body = transferRequest(t, http.MethodPost, importURL, "set-transfer-token", string(payload))
	if code != http.StatusOK {
		t.Fatalf("an import with the right token returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var out map[string]interface{}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decode the import response: %v", err)
	}
	if imported, _ := out["imported"].(float64); imported != 3 {
		t.Fatalf("the import reports %v validator rows written, want 3: %s", out["imported"], body)
	}
	for _, ks := range keystores {
		if strings.Contains(body, ks.SecretKey) {
			t.Fatalf("the import response carries a validator secret key")
		}
	}

	want := eligibleValidatorIDs(t, sourceRegistry)
	got := eligibleValidatorIDs(t, targetRegistry)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("the target admits %v, want the source's %v", got, want)
	}
	reported, _ := out["eligible_validator_ids"].([]interface{})
	reportedIDs := make([]string, 0, len(reported))
	for _, id := range reported {
		text, _ := id.(string)
		reportedIDs = append(reportedIDs, text)
	}
	if strings.Join(reportedIDs, ",") != strings.Join(want, ",") {
		t.Fatalf("the import response names %v as eligible, want %v", reportedIDs, want)
	}

	entries, err := os.ReadDir(targetKeys)
	if err != nil {
		t.Fatalf("read the target keystore directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("the import wrote %d keystore files, want 0", len(entries))
	}
}
