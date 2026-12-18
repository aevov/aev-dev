package handlers

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// validatorFixture is one validator a handler test registers: its id, the wallet
// address its blocks are produced under, and the directory holding the keystore
// file with its BIP-340 voting key.
type validatorFixture struct {
	ID      string
	Address string
	Dir     string
}

// registerValidator writes what the eligibility rule reads: the validator row,
// the paired network registry row at the default reputation and online status,
// the 0600 keystore file holding the key, and — when staked is true — one active
// stake at the staking minimum. With staked false the validator satisfies every
// other condition and is refused for having nothing staked, which is the row the
// read reports as ineligible with a reason.
func registerValidator(t *testing.T, app *pocketbase.PocketBase, reg *validators.Registry, keystoreDir string, staked bool) validatorFixture {
	t.Helper()

	store, err := validatorstore.NewStore(keystoreDir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	ks, err := walletstore.Generate()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	id := validatorstore.ValidatorID(ks.PublicKey)
	if err := store.Save(id, ks); err != nil {
		t.Fatalf("save keystore: %v", err)
	}

	ctx := context.Background()
	v, err := reg.Create(ctx, validators.Validator{
		ID:            id,
		PublicKey:     ks.PublicKey,
		WalletAddress: ks.Address,
		NodeID:        id,
	})
	if err != nil {
		t.Fatalf("register validator: %v", err)
	}
	if err := reg.EnsureNetworkNode(ctx, v, ""); err != nil {
		t.Fatalf("ensure network node: %v", err)
	}
	if staked {
		writeStake(t, app, reg, v.NodeID, v.WalletAddress)
	}

	return validatorFixture{ID: id, Address: v.WalletAddress, Dir: keystoreDir}
}

// writeStake inserts one active stake at the staking minimum, the record a
// validator's stake read counts.
func writeStake(t *testing.T, app *pocketbase.PocketBase, reg *validators.Registry, nodeID, wallet string) {
	t.Helper()
	collection, err := app.Dao().FindCollectionByNameOrId(validators.StakesCollection)
	if err != nil {
		t.Fatalf("stakes collection: %v", err)
	}
	record := models.NewRecord(collection)
	record.Set("stake_id", "stake_handler_"+nodeID)
	record.Set("node_id", nodeID)
	record.Set("wallet_address", wallet)
	record.Set("amount", reg.MinimumStake())
	record.Set("currency", "AQ")
	record.Set("started_at", time.Now())
	record.Set("locked_until", time.Now().AddDate(0, 0, 30))
	record.Set("slashed", false)
	if err := app.Dao().SaveRecord(record); err != nil {
		t.Fatalf("write stake: %v", err)
	}
}

// newVotingExplorerNode builds a node that votes with every key in keystoreDir
// and produces n blocks under the given producer address. Start is not called:
// ProduceBlock appends locally and casts the votes, so the reads below need no
// listener.
func newVotingExplorerNode(t *testing.T, reg *validators.Registry, keystoreDir, producerAddress string, n int) *p2p.Node {
	t.Helper()
	node, err := p2p.NewNode(p2p.Config{
		NodeID:          "validator-explorer-test",
		ListenTCP:       "127.0.0.1:0",
		MasterKey:       bytes.Repeat([]byte("k"), 32),
		ProducerAddress: producerAddress,
		GenesisTime:     time.Now().Add(-time.Hour),
	})
	if err != nil {
		t.Fatalf("new node: %v", err)
	}
	keys, err := validatorstore.NewStore(keystoreDir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	if err := node.UseVoting(&p2p.Voting{Registry: reg, Keys: keys}); err != nil {
		t.Fatalf("use voting: %v", err)
	}
	for i := 0; i < n; i++ {
		if _, err := node.ProduceBlock(50.0, nil); err != nil {
			t.Fatalf("produce block %d: %v", i, err)
		}
	}
	return node
}

// newValidatorRouter registers the chain reads with a registry attached, which
// is the shape the deployment leaves them in once a validator set exists.
func newValidatorRouter(t *testing.T, node *p2p.Node, reg *validators.Registry) *httptest.Server {
	t.Helper()
	h := NewChainHandlers(node)
	h.UseRegistry(reg)
	e := echo.New()
	g := e.Group("/api/aevovop/chain")
	g.GET("/blocks/:height", h.BlockByHeight)
	g.GET("/validators", h.Validators)
	return httptest.NewServer(e)
}

// TestValidatorRegisterWritesTheRowAndTheKeystore grades the registration
// endpoint against a real database: one POST writes the validator row, its
// paired network registry row and the wallet row, leaves a 0600 keystore file in
// the directory the node votes from, and returns public material only. The secret
// is read back from the keystore file and checked against the response body, so
// the row fails when the handler returns it.
func TestValidatorRegisterWritesTheRowAndTheKeystore(t *testing.T) {
	app := bootstrapApp(t)
	dir := filepath.Join(t.TempDir(), "validators")
	keys, err := validatorstore.NewStore(dir)
	if err != nil {
		t.Fatalf("keystore store: %v", err)
	}
	vh, err := NewValidatorHandlers(app, keys)
	if err != nil {
		t.Fatalf("validator handlers: %v", err)
	}

	e := echo.New()
	e.POST("/validators/register", vh.Register)
	srv := httptest.NewServer(e)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/validators/register", "application/json", nil)
	if err != nil {
		t.Fatalf("POST register: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register returned status %d, want %d: %s", resp.StatusCode, http.StatusCreated, body)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	id, _ := out["validator_id"].(string)
	pub, _ := out["public_key"].(string)
	if id == "" || pub == "" {
		t.Fatalf("response carries no validator id or public key: %s", body)
	}
	if want := validatorstore.ValidatorID(pub); id != want {
		t.Fatalf("returned id %s, want the derivation of the public key: %s", id, want)
	}
	if nodeID, _ := out["node_id"].(string); nodeID != id {
		t.Fatalf("node id %s, want the validator id %s", nodeID, id)
	}
	addr, _ := out["wallet_address"].(string)
	if !strings.HasPrefix(addr, "AEV") || len(addr) != 43 {
		t.Fatalf("wallet address %q is not an AEV address", addr)
	}
	if eligible, _ := out["eligible"].(bool); eligible {
		t.Fatalf("a validator with no stake reports itself eligible")
	}
	if reason, _ := out["reason"].(string); reason == "" {
		t.Fatalf("an ineligible validator returned no reason")
	}

	// The secret stays in the keystore file and never reaches the response.
	loaded, err := keys.Load(id)
	if err != nil {
		t.Fatalf("load the keystore: %v", err)
	}
	if loaded.SecretKey == "" {
		t.Fatalf("the keystore file holds no secret")
	}
	if strings.Contains(string(body), loaded.SecretKey) {
		t.Fatalf("the response body carries the secret key")
	}
	if strings.Contains(strings.ToLower(string(body)), "secret") {
		t.Fatalf("the response body names a secret field")
	}

	info, err := os.Stat(keys.Path(id))
	if err != nil {
		t.Fatalf("keystore file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != walletstore.KeystorePerm {
		t.Fatalf("keystore file mode %o, want %o", perm, walletstore.KeystorePerm)
	}

	reg := validators.NewRegistry(app)
	registered, err := reg.List(context.Background())
	if err != nil {
		t.Fatalf("registry list: %v", err)
	}
	if len(registered) != 1 || registered[0].ID != id {
		t.Fatalf("the registry holds %d validators, want the one registered", len(registered))
	}
	rows, err := app.Dao().FindRecordsByFilter(validators.NodesCollection,
		"node_id = {:id}", "", 0, 0, map[string]interface{}{"id": id})
	if err != nil {
		t.Fatalf("read the network registry: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("the network registry holds %d rows for %s, want 1", len(rows), id)
	}
}

// TestChainValidatorsReportsTheRegisteredSet grades both surfaces a validator
// runtime exposes. /chain/validators reports the registered set with the figures
// the eligibility rule reads, the quorum and the selection; the block detail
// carries the three verified approvals the node's own keys produced. A fourth
// registered validator with no stake is reported as ineligible with a reason and
// stays out of the selected set, which is the row that fails when the read
// counts every registered validator as eligible.
func TestChainValidatorsReportsTheRegisteredSet(t *testing.T) {
	app := bootstrapApp(t)
	reg := validators.NewRegistry(app)
	dir := filepath.Join(t.TempDir(), "validators")

	staked := make([]validatorFixture, 0, 3)
	for i := 0; i < 3; i++ {
		staked = append(staked, registerValidator(t, app, reg, dir, true))
	}
	unstaked := registerValidator(t, app, reg, dir, false)

	node := newVotingExplorerNode(t, reg, dir, staked[0].Address, 1)
	srv := newValidatorRouter(t, node, reg)
	defer srv.Close()

	var set struct {
		ValidatorCount int                      `json:"validator_count"`
		EligibleCount  int                      `json:"eligible_count"`
		Quorum         int                      `json:"quorum"`
		MinStakeAEV    string                   `json:"min_stake_aev"`
		FinalityDepth  int                      `json:"finality_depth"`
		Selected       []string                 `json:"selected"`
		Note           string                   `json:"note"`
		Validators     []map[string]interface{} `json:"validators"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/validators", &set)

	if set.ValidatorCount != 4 {
		t.Fatalf("validator_count = %d, want the 4 registered", set.ValidatorCount)
	}
	if set.EligibleCount != 3 {
		t.Fatalf("eligible_count = %d, want the 3 staked validators", set.EligibleCount)
	}
	if set.Quorum != 3 {
		t.Fatalf("quorum = %d, want 3 over three eligible validators", set.Quorum)
	}
	if set.FinalityDepth != 6 {
		t.Fatalf("finality_depth = %d, want the adopted depth of 6", set.FinalityDepth)
	}
	if set.MinStakeAEV == "" {
		t.Fatalf("the read reports no staking minimum")
	}
	if set.Note != "" {
		t.Fatalf("the read reports a selection shortfall for a set of three: %q", set.Note)
	}
	if len(set.Selected) != 3 {
		t.Fatalf("selected holds %d validators, want 3: %v", len(set.Selected), set.Selected)
	}
	got := append([]string(nil), set.Selected...)
	sort.Strings(got)
	want := []string{staked[0].ID, staked[1].ID, staked[2].ID}
	sort.Strings(want)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("selected = %v, want the staked validators %v", got, want)
		}
	}
	foundUnstaked := false
	for _, row := range set.Validators {
		if row["validator_id"] != unstaked.ID {
			continue
		}
		foundUnstaked = true
		if eligible, _ := row["eligible"].(bool); eligible {
			t.Fatalf("a validator with no stake reads as eligible")
		}
		if reason, _ := row["reason"].(string); reason == "" {
			t.Fatalf("the ineligible validator reads with no reason")
		}
	}
	if !foundUnstaked {
		t.Fatalf("the read omits the validator with no stake")
	}

	var detail struct {
		Height        int64  `json:"height"`
		Hash          string `json:"hash"`
		ApprovalCount int    `json:"approval_count"`
		Quorum        int    `json:"quorum"`
		QuorumReached bool   `json:"quorum_reached"`
		Votes         []struct {
			ValidatorID string `json:"validator_id"`
			Decision    string `json:"decision"`
			PublicKey   string `json:"public_key"`
			Verified    bool   `json:"verified"`
		} `json:"votes"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/blocks/1", &detail)

	if detail.Height != 1 {
		t.Fatalf("block detail reports height %d, want 1", detail.Height)
	}
	committed, ok := node.BlockAtHeight(1)
	if !ok {
		t.Fatalf("the node has no block at height 1")
	}
	if detail.Hash != hex.EncodeToString(committed.Hash[:]) {
		t.Fatalf("block detail hash %s, want the chain's %x", detail.Hash, committed.Hash)
	}
	if len(detail.Votes) != 3 {
		t.Fatalf("block detail carries %d votes, want the 3 the node's keys cast", len(detail.Votes))
	}
	if detail.ApprovalCount != 3 {
		t.Fatalf("approval_count = %d, want 3", detail.ApprovalCount)
	}
	if detail.Quorum != 3 {
		t.Fatalf("quorum = %d, want 3", detail.Quorum)
	}
	if !detail.QuorumReached {
		t.Fatalf("a block at the quorum reads as not reaching it")
	}
	seen := make(map[string]bool, 3)
	for _, vote := range detail.Votes {
		if !vote.Verified {
			t.Fatalf("the detail marks a vote from %s as unverified", vote.ValidatorID)
		}
		if vote.Decision != chain.VoteApprove {
			t.Fatalf("the detail carries a %q decision from %s, want %q", vote.Decision, vote.ValidatorID, chain.VoteApprove)
		}
		if vote.PublicKey == "" {
			t.Fatalf("the detail carries a vote from %s with no public key", vote.ValidatorID)
		}
		seen[vote.ValidatorID] = true
	}
	if len(seen) != 3 {
		t.Fatalf("the detail carries votes from %d distinct validators, want 3", len(seen))
	}
}
