package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aevov/aevovop/internal/handlers"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase/models"
)

// postJSON sends one request with a JSON body to the served route, carrying the
// bearer header when bearer is non-empty. It returns the status and the body.
func postJSON(t *testing.T, method, url, bearer, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	read, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the response: %v", err)
	}
	return resp.StatusCode, string(read)
}

type calculateResponse struct {
	Reward struct {
		ID         string `json:"id"`
		NodeID     string `json:"node_id"`
		Type       string `json:"type"`
		Amount     int64  `json:"amount"`
		BaseAmount int64  `json:"base_amount"`
	} `json:"reward"`
	Eligible bool   `json:"eligible"`
	Reason   string `json:"reason"`
}

type distributionResponse struct {
	BatchID           string   `json:"batch_id"`
	TotalAmount       int64    `json:"total_amount"`
	TotalRewards      int      `json:"total_rewards"`
	SuccessfulRewards int      `json:"successful_rewards"`
	FailedRewards     int      `json:"failed_rewards"`
	Errors            []string `json:"errors"`
}

type historyResponse struct {
	NodeID       string `json:"node_id"`
	TotalRewards int64  `json:"total_rewards"`
	RewardCount  int    `json:"reward_count"`
}

// TestRewardRoutesCalculateDistributeAndHistory drives the four reward endpoints
// over HTTP on a route table that registers them with the same paths and the same
// token gate the node registers them under. The route is the surface a caller
// uses, so the test reads the JSON the caller reads: a calculation for a node the
// registry holds online, the row that calculation stored, a distribution that
// credits the node wallet, and the history that reports the credit.
//
// The amounts are base units and the reads are counts. No response carries a
// price per unit.
func TestRewardRoutesCalculateDistributeAndHistory(t *testing.T) {
	app := bootstrapRouteApp(t)
	ctx := context.Background()

	// The handler reads AEV_TREASURY_SECKEY at construction and stops the
	// process on a value it rejects, so the ambient value is cleared here to keep
	// the run independent of the environment it is started in.
	t.Setenv("AEV_TREASURY_SECKEY", "")

	nodeID := "node-route"
	publicKey := func() string {
		sum := sha256.Sum256([]byte("reward-route-test:" + nodeID))
		return hex.EncodeToString(sum[:])
	}()

	collection, err := app.Dao().FindCollectionByNameOrId("neurosymbolic_nodes")
	if err != nil {
		t.Fatalf("node collection: %v", err)
	}
	nodeRow := models.NewRecord(collection)
	nodeRow.Set("node_id", nodeID)
	nodeRow.Set("public_key", publicKey)
	nodeRow.Set("reputation_score", 80)
	nodeRow.Set("status", "online")
	if err := app.Dao().SaveRecord(nodeRow); err != nil {
		t.Fatalf("save node row: %v", err)
	}

	wallets := rewards.NewWalletManager(app)
	wallet, err := wallets.CreateWallet(ctx, nodeID, publicKey)
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}

	rewardsHandlers := handlers.NewRewardsHandlers(app)

	e := echo.New()
	api := e.Group("/api/aevovop")
	api.Use(tokenGate())
	api.POST("/rewards/calculate", rewardsHandlers.CalculateReward)
	api.POST("/rewards/distribute", rewardsHandlers.DistributeRewards)
	api.POST("/rewards/distribute/auto", rewardsHandlers.AutoDistributeRewards)
	api.GET("/rewards/history/:nodeID", rewardsHandlers.GetRewardHistory)
	srv := httptest.NewServer(e)
	defer srv.Close()

	t.Setenv(apiTokenEnv, "rewards-route-token")
	base := srv.URL + "/api/aevovop"

	if code, body := postJSON(t, http.MethodPost, base+"/rewards/calculate", "", `{"node_id":"`+nodeID+`","type":"validation"}`); code != http.StatusUnauthorized {
		t.Fatalf("a calculation with no token returned %d, want %d: %s", code, http.StatusUnauthorized, body)
	}

	code, body := postJSON(t, http.MethodPost, base+"/rewards/calculate", "rewards-route-token",
		`{"node_id":"`+nodeID+`","type":"validation"}`)
	if code != http.StatusOK {
		t.Fatalf("calculate returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var calculated calculateResponse
	if err := json.Unmarshal([]byte(body), &calculated); err != nil {
		t.Fatalf("decode the calculation: %v", err)
	}
	if !calculated.Eligible {
		t.Fatalf("calculation refused: %s", calculated.Reason)
	}
	if calculated.Reward.ID == "" {
		t.Fatalf("the calculation carries no id: %s", body)
	}
	// Reputation 80 sits in the 80-100 band at 1.5 and validation base is 10 AQ,
	// with no stake so no bonus: 15,000,000 base units.
	if got, want := calculated.Reward.Amount, int64(15000000); got != want {
		t.Errorf("calculated amount = %d, want %d", got, want)
	}
	if got, want := calculated.Reward.BaseAmount, int64(10*rewards.BaseUnitsPerAEV); got != want {
		t.Errorf("base amount = %d, want %d", got, want)
	}

	row, err := app.Dao().FindFirstRecordByFilter("reward_distributions", "distribution_id = {:id}",
		map[string]interface{}{"id": calculated.Reward.ID})
	if err != nil {
		t.Fatalf("the stored row is not readable by the id the response carries: %v", err)
	}
	if got := row.GetString("status"); got != "pending" {
		t.Errorf("stored status = %q, want %q", got, "pending")
	}
	if got, want := row.GetString("node_id"), nodeID; got != want {
		t.Errorf("stored node_id = %q, want %q", got, want)
	}

	code, body = postJSON(t, http.MethodPost, base+"/rewards/distribute", "rewards-route-token",
		`{"reward_ids":["`+calculated.Reward.ID+`"]}`)
	if code != http.StatusOK {
		t.Fatalf("distribute returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var distributed distributionResponse
	if err := json.Unmarshal([]byte(body), &distributed); err != nil {
		t.Fatalf("decode the distribution: %v", err)
	}
	if distributed.SuccessfulRewards != 1 || distributed.FailedRewards != 0 {
		t.Fatalf("distribution counts = %d successful and %d failed, want 1 and 0: %v",
			distributed.SuccessfulRewards, distributed.FailedRewards, distributed.Errors)
	}
	if distributed.TotalAmount != calculated.Reward.Amount {
		t.Errorf("distributed total = %d, want %d", distributed.TotalAmount, calculated.Reward.Amount)
	}

	balance, err := wallets.GetBalance(ctx, wallet.Address)
	if err != nil {
		t.Fatalf("read the balance: %v", err)
	}
	if balance.Balance != calculated.Reward.Amount {
		t.Errorf("wallet balance = %d, want %d", balance.Balance, calculated.Reward.Amount)
	}

	// A second distribution of the same id finds no pending row, so the wallet is
	// not credited twice.
	code, body = postJSON(t, http.MethodPost, base+"/rewards/distribute", "rewards-route-token",
		`{"reward_ids":["`+calculated.Reward.ID+`"]}`)
	if code != http.StatusOK {
		t.Fatalf("the second distribute returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var repeated distributionResponse
	if err := json.Unmarshal([]byte(body), &repeated); err != nil {
		t.Fatalf("decode the repeated distribution: %v", err)
	}
	if repeated.SuccessfulRewards != 0 || repeated.TotalRewards != 0 {
		t.Errorf("the repeated distribution counted %d successful of %d", repeated.SuccessfulRewards, repeated.TotalRewards)
	}
	after, err := wallets.GetBalance(ctx, wallet.Address)
	if err != nil {
		t.Fatalf("read the balance again: %v", err)
	}
	if after.Balance != balance.Balance {
		t.Errorf("the balance moved from %d to %d on a repeated distribution", balance.Balance, after.Balance)
	}

	// The history read is a GET, so it stays public under the gate.
	code, body = postJSON(t, http.MethodGet, base+"/rewards/history/"+nodeID, "", "")
	if code != http.StatusOK {
		t.Fatalf("history returned %d, want %d: %s", code, http.StatusOK, body)
	}
	var history historyResponse
	if err := json.Unmarshal([]byte(body), &history); err != nil {
		t.Fatalf("decode the history: %v", err)
	}
	if history.RewardCount != 1 {
		t.Errorf("history reward count = %d, want 1", history.RewardCount)
	}
	if history.TotalRewards != calculated.Reward.Amount {
		t.Errorf("history total = %d, want %d", history.TotalRewards, calculated.Reward.Amount)
	}
}
