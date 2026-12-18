package handlers

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/emission"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/labstack/echo/v5"
)

// newExplorerNode builds a gossip node with a valid producer address and
// produces n empty blocks. Start is not called: the chain exists after
// NewNode and ProduceBlock appends locally, so the explorer reads need no
// listener.
func newExplorerNode(t *testing.T, n int) *p2p.Node {
	t.Helper()
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	addr := walletstore.DeriveAddress(hex.EncodeToString(key.Public))
	node, err := p2p.NewNode(p2p.Config{
		NodeID:          "explorer-test",
		ListenTCP:       "127.0.0.1:0",
		MasterKey:       bytes.Repeat([]byte("k"), 32),
		ProducerAddress: addr,
		GenesisTime:     time.Now().Add(-time.Hour),
	})
	if err != nil {
		t.Fatalf("new node: %v", err)
	}
	for i := 0; i < n; i++ {
		if _, err := node.ProduceBlock(50.0, nil); err != nil {
			t.Fatalf("produce block %d: %v", i, err)
		}
	}
	return node
}

// newExplorerRouter registers the chain routes on a bare echo router and
// returns an httptest server backed by it.
func newExplorerRouter(t *testing.T, node *p2p.Node) *httptest.Server {
	t.Helper()
	h := NewChainHandlers(node)
	e := echo.New()
	g := e.Group("/api/aevovop/chain")
	g.GET("/tip", h.Tip)
	g.GET("/blocks", h.Blocks)
	g.GET("/blocks/:height", h.BlockByHeight)
	g.GET("/mempool", h.Mempool)
	g.GET("/validators", h.Validators)
	g.GET("/emission", h.Emission)
	return httptest.NewServer(e)
}

func getJSON(t *testing.T, url string, out interface{}) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}
}

func TestExplorerTipAndFinality(t *testing.T) {
	const heights = 8
	node := newExplorerNode(t, heights)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	var tip struct {
		Height         int64  `json:"height"`
		Hash           string `json:"hash"`
		FinalizedHeight int64 `json:"finalized_height"`
		FinalityDepth  int64  `json:"finality_depth"`
		TxCount        int    `json:"tx_count"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/tip", &tip)

	if tip.Height != heights {
		t.Errorf("tip height = %d, want %d", tip.Height, heights)
	}
	if tip.FinalityDepth != 6 {
		t.Errorf("finality depth = %d, want 6", tip.FinalityDepth)
	}
	wantFinalized := int64(heights - 6)
	if tip.FinalizedHeight != wantFinalized {
		t.Errorf("finalized height = %d, want %d", tip.FinalizedHeight, wantFinalized)
	}
	if tip.TxCount != 0 {
		t.Errorf("tip tx count = %d, want 0 (empty blocks)", tip.TxCount)
	}
	if len(tip.Hash) != 64 {
		t.Errorf("tip hash length = %d, want 64 hex chars", len(tip.Hash))
	}
}

func TestExplorerBlocksListAndDetail(t *testing.T) {
	const heights = 8
	node := newExplorerNode(t, heights)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	var list struct {
		TipHeight int64       `json:"tip_height"`
		Count     int         `json:"count"`
		Blocks    []blockView `json:"blocks"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/blocks?limit=20", &list)

	if list.TipHeight != heights {
		t.Errorf("tip height = %d, want %d", list.TipHeight, heights)
	}
	// The listing includes the genesis block at height 0, so heights+1 blocks.
	if list.Count != heights+1 {
		t.Errorf("block count = %d, want %d (heights 0..%d)", list.Count, heights+1, heights)
	}
	// Newest first.
	if len(list.Blocks) >= 2 && list.Blocks[0].Height != heights {
		t.Errorf("first block height = %d, want %d (newest first)", list.Blocks[0].Height, heights)
	}
	if len(list.Blocks) >= 2 && list.Blocks[1].Height != heights-1 {
		t.Errorf("second block height = %d, want %d", list.Blocks[1].Height, heights-1)
	}

	// Finality flag: a block is final once 6 sit on top, so height <= tip-6.
	wantFinalized := int64(heights - 6)
	for _, b := range list.Blocks {
		want := b.Height <= wantFinalized
		if b.Finalized != want {
			t.Errorf("block %d finalized = %v, want %v", b.Height, b.Finalized, want)
		}
	}

	// One block detail carries the same subsidy the emission package computes.
	var detail blockView
	getJSON(t, srv.URL+"/api/aevovop/chain/blocks/"+strconv.FormatInt(heights, 10), &detail)
	if detail.Height != heights {
		t.Errorf("detail height = %d, want %d", detail.Height, heights)
	}
	wantSubsidy, err := emission.BlockSubsidyAtHeight(heights)
	if err != nil {
		t.Fatalf("subsidy: %v", err)
	}
	if detail.SubsidyBaseUnits != wantSubsidy {
		t.Errorf("block subsidy = %d, want %d", detail.SubsidyBaseUnits, wantSubsidy)
	}
	if detail.ProducerAddress == "" {
		t.Errorf("block has no producer address")
	}
}

func TestExplorerEmissionProgress(t *testing.T) {
	const heights = 8
	node := newExplorerNode(t, heights)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	var em struct {
		CapBaseUnits    int64 `json:"cap_base_units"`
		IssuedBaseUnits int64 `json:"issued_base_units"`
		RemainingBaseUn int64 `json:"remaining_base_units"`
		TipHeight       int64 `json:"tip_height"`
		Epoch           int64 `json:"epoch"`
		HalvingPeriod   int64 `json:"halving_period"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/emission", &em)

	if em.CapBaseUnits != emission.CapBaseUnits {
		t.Errorf("cap = %d, want %d", em.CapBaseUnits, emission.CapBaseUnits)
	}
	if em.TipHeight != heights {
		t.Errorf("tip height = %d, want %d", em.TipHeight, heights)
	}

	// Issued-so-far is the sum of block subsidies from height 1 to the tip,
	// computed independently here against the emission package.
	var wantIssued int64
	for h := int64(1); h <= heights; h++ {
		s, err := emission.BlockSubsidyAtHeight(h)
		if err != nil {
			t.Fatalf("subsidy %d: %v", h, err)
		}
		wantIssued += s
	}
	if em.IssuedBaseUnits != wantIssued {
		t.Errorf("issued = %d, want %d", em.IssuedBaseUnits, wantIssued)
	}
	if em.RemainingBaseUn != emission.CapBaseUnits-wantIssued {
		t.Errorf("remaining = %d, want %d", em.RemainingBaseUn, emission.CapBaseUnits-wantIssued)
	}
	if em.Epoch != 0 {
		t.Errorf("epoch = %d, want 0 at height %d", em.Epoch, heights)
	}
	if em.HalvingPeriod != 0 {
		t.Errorf("halving period = %d, want 0", em.HalvingPeriod)
	}
}

func TestExplorerValidatorsShortfall(t *testing.T) {
	node := newExplorerNode(t, 3)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	var v struct {
		MinValidators int      `json:"min_validators"`
		EligibleCount int      `json:"eligible_count"`
		Selected      []string `json:"selected"`
		Note          string   `json:"note"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/validators", &v)

	if v.MinValidators != 3 {
		t.Errorf("min validators = %d, want 3", v.MinValidators)
	}
	if v.EligibleCount != 1 {
		t.Errorf("eligible count = %d, want 1 (solo node)", v.EligibleCount)
	}
	// A solo node cannot reach the 3-validator floor, so the selection is empty
	// and the response names the shortfall rather than inventing validators.
	if len(v.Selected) != 0 {
		t.Errorf("selected = %v, want empty on a solo node", v.Selected)
	}
	if v.Note == "" {
		t.Errorf("expected a shortfall note on a solo node")
	}
}

func TestExplorerMempoolEmpty(t *testing.T) {
	node := newExplorerNode(t, 2)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	var mp struct {
		Count int `json:"count"`
		Txs   []map[string]interface{} `json:"txs"`
	}
	getJSON(t, srv.URL+"/api/aevovop/chain/mempool", &mp)
	if mp.Count != 0 {
		t.Errorf("mempool count = %d, want 0", mp.Count)
	}
	if len(mp.Txs) != 0 {
		t.Errorf("mempool txs = %d, want 0", len(mp.Txs))
	}
}

// TestExplorerNoPerUnitValuation grades the money check on the published
// surfaces: the explorer JSON carries counts and heights, and no field named
// like a price. The AEV strings are unit counts at 6 decimals, never a price.
func TestExplorerNoPerUnitValuation(t *testing.T) {
	node := newExplorerNode(t, 3)
	srv := newExplorerRouter(t, node)
	defer srv.Close()

	for _, path := range []string{"/chain/tip", "/chain/blocks", "/chain/emission", "/chain/validators", "/chain/mempool"} {
		resp, err := http.Get(srv.URL + "/api/aevovop" + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		var raw map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
			resp.Body.Close()
			t.Fatalf("decode %s: %v", path, err)
		}
		resp.Body.Close()
		for key := range raw {
			lk := strings.ToLower(key)
			if strings.Contains(lk, "price") || strings.Contains(lk, "value") || strings.Contains(lk, "usd") || strings.Contains(lk, "fiat") || strings.Contains(lk, "cost") {
				t.Errorf("%s carries a valuation field %q", path, key)
			}
		}
	}
}