package handlers

import (
	"context"
	"encoding/hex"
	"net/http"
	"strconv"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/emission"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/validators"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase/apis"
)

// ChainHandlers serves the block-explorer read API over a running node. Every
// endpoint prints counts, heights, hashes and emission progress in base units
// or whole AEV; none prints a price per AQ, per the estate's money check.
type ChainHandlers struct {
	node *p2p.Node
	cfg  chain.ChainConfig
	// registry is the validator set. A nil registry means the node runs
	// without one: the validator read reports the local node's own standing and
	// a block reports its approvals against a quorum of zero.
	registry *validators.Registry
}

// NewChainHandlers builds the explorer handlers over a started node.
func NewChainHandlers(node *p2p.Node) *ChainHandlers {
	return &ChainHandlers{node: node, cfg: chain.DefaultConfig()}
}

// UseRegistry attaches the validator set the eligibility rule reads.
func (h *ChainHandlers) UseRegistry(r *validators.Registry) { h.registry = r }

// voteView is one block vote as the explorer prints it: the identity, the
// decision and the public key the signature is over, plus whether the
// signature verifies against the block's own hash.
type voteView struct {
	ValidatorID string `json:"validator_id"`
	Decision    string `json:"decision"`
	PublicKey   string `json:"public_key"`
	Verified    bool   `json:"verified"`
}

// blockView is the JSON shape of one block for the explorer list and detail.
type blockView struct {
	Height            int64      `json:"height"`
	Hash              string     `json:"hash"`
	ParentHash        string     `json:"parent_hash"`
	MerkleRoot        string     `json:"merkle_root"`
	Timestamp         string     `json:"timestamp"`
	ProducerAddress   string     `json:"producer_address"`
	ContributionScore float64    `json:"contribution_score"`
	TxCount           int        `json:"tx_count"`
	TxHashes          []string   `json:"tx_hashes"`
	OduCoordinate     int        `json:"odu_coordinate"`
	Finalized         bool       `json:"finalized"`
	SubsidyBaseUnits  int64      `json:"subsidy_base_units"`
	SubsidyAEV        string     `json:"subsidy_aev"`
	Votes             []voteView `json:"votes"`
	ApprovalCount     int        `json:"approval_count"`
	Quorum            int        `json:"quorum"`
	QuorumReached     bool       `json:"quorum_reached"`
}

// currentQuorum returns the approvals a block needs. With no registry attached
// the answer is zero, which reads as "no quorum rule on this node".
func (h *ChainHandlers) currentQuorum() int {
	if h.registry == nil {
		return 0
	}
	quorum, err := h.registry.Quorum(context.Background())
	if err != nil {
		return 0
	}
	return quorum
}

func (h *ChainHandlers) viewBlock(b *chain.Block, quorum int) blockView {
	_, finalized := h.node.TipAndFinalized()
	hashes := make([]string, 0, len(b.TxHashes))
	for _, h := range b.TxHashes {
		hashes = append(hashes, hex.EncodeToString(h[:]))
	}
	subsidy, err := emission.BlockSubsidyAtHeight(b.Height)
	if err != nil {
		subsidy = 0
	}

	votes := make([]voteView, 0, len(b.Votes))
	for _, v := range b.Votes {
		votes = append(votes, voteView{
			ValidatorID: v.ValidatorID,
			Decision:    v.Decision,
			PublicKey:   v.PublicKey,
			Verified:    chain.VerifyVote(b.Hash, v) == nil,
		})
	}

	return blockView{
		Height:            b.Height,
		Hash:              hex.EncodeToString(b.Hash[:]),
		ParentHash:        hex.EncodeToString(b.ParentHash[:]),
		MerkleRoot:        hex.EncodeToString(b.MerkleRoot[:]),
		Timestamp:         b.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
		ProducerAddress:   b.ProducerAddress,
		ContributionScore: b.ContributionScore,
		TxCount:           len(b.TxHashes),
		TxHashes:          hashes,
		OduCoordinate:     b.OduCoordinate,
		Finalized:         b.Height <= finalized,
		SubsidyBaseUnits:  subsidy,
		SubsidyAEV:        formatAEV(subsidy),
		Votes:             votes,
		ApprovalCount:     b.ApprovalCount(),
		Quorum:            quorum,
		QuorumReached:     quorum > 0 && b.ApprovalCount() >= quorum,
	}
}

// Tip reports the chain head: height, hash, finality and the producer.
func (h *ChainHandlers) Tip(c echo.Context) error {
	tip := h.node.TipBlock()
	tipHeight, finalized := h.node.TipAndFinalized()
	return c.JSON(http.StatusOK, map[string]interface{}{
		"height":           tipHeight,
		"hash":             hex.EncodeToString(tip.Hash[:]),
		"parent_hash":      hex.EncodeToString(tip.ParentHash[:]),
		"timestamp":        tip.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
		"producer_address": tip.ProducerAddress,
		"tx_count":         len(tip.TxHashes),
		"finalized_height": finalized,
		"finality_depth":   h.cfg.FinalityDepth,
		"block_interval_s": int(h.cfg.BlockInterval.Seconds()),
	})
}

// Blocks returns recent blocks, newest first. limit defaults to 20, capped at
// 100; offset skips that many newest blocks.
func (h *ChainHandlers) Blocks(c echo.Context) error {
	limit := queryInt(c, "limit", 20, 1, 100)
	offset := queryInt(c, "offset", 0, 0, 1<<30)

	tipHeight, _ := h.node.TipAndFinalized()
	end := tipHeight - int64(offset)
	if end > tipHeight {
		end = tipHeight
	}
	start := end - int64(limit) + 1
	if start < 0 {
		start = 0
	}

	blocks := make([]blockView, 0, end-start+1)
	quorum := h.currentQuorum()
	for height := end; height >= start; height-- {
		b, ok := h.node.BlockAtHeight(height)
		if !ok {
			continue
		}
		blocks = append(blocks, h.viewBlock(b, quorum))
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"tip_height": tipHeight,
		"count":      len(blocks),
		"blocks":     blocks,
	})
}

// BlockByHeight returns one block, its transactions and its validator votes.
func (h *ChainHandlers) BlockByHeight(c echo.Context) error {
	height, err := strconv.ParseInt(c.PathParam("height"), 10, 64)
	if err != nil || height < 0 {
		return apis.NewBadRequestError("invalid height", err)
	}
	b, ok := h.node.BlockAtHeight(height)
	if !ok {
		return apis.NewNotFoundError("block not found", nil)
	}
	return c.JSON(http.StatusOK, h.viewBlock(b, h.currentQuorum()))
}

// Mempool reports pending transactions without removing them.
func (h *ChainHandlers) Mempool(c echo.Context) error {
	snapshot := h.node.MempoolSnapshot()
	txs := make([]map[string]interface{}, 0, len(snapshot))
	for _, tx := range snapshot {
		hash := p2p.TxHash(tx)
		txs = append(txs, map[string]interface{}{
			"hash":           hex.EncodeToString(hash[:]),
			"from":           tx.From,
			"to":             tx.To,
			"amount_base":    tx.Amount,
			"amount_aev":     formatAEV(tx.Amount),
			"fee_base":       tx.Fee,
			"fee_aev":        formatAEV(tx.Fee),
			"nonce":          tx.Nonce,
			"memo":           tx.Memo,
			"public_key":     tx.PublicKey,
			"signature":      tx.Signature,
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"count": len(txs),
		"txs":   txs,
	})
}

// Validators reports the registered validator set with the figures the
// eligibility rule reads: reputation from the network registry, the active
// stake from the stakes collection, and the online status. With a registry
// attached it also reports the quorum a block must reach and the selection
// Proof-of-Coherence makes; with none attached it reports this node's own
// standing, so a solo local node still answers honestly rather than inventing
// validators.
func (h *ChainHandlers) Validators(c echo.Context) error {
	if h.registry == nil {
		return h.localValidators(c)
	}

	ctx := c.Request().Context()
	registered, err := h.registry.List(ctx)
	if err != nil {
		return internalError("reading the validator set", err)
	}
	quorum, quorumErr := h.registry.Quorum(ctx)
	selected, selectErr := h.registry.Select(ctx, h.cfg.MaxValidators)

	resp := map[string]interface{}{
		"min_validators":  h.cfg.MinValidators,
		"max_validators":  h.cfg.MaxValidators,
		"min_reputation":  h.cfg.MinReputation,
		"min_stake":       h.registry.MinimumStake(),
		"min_stake_aev":   formatAEV(h.registry.MinimumStake()),
		"finality_depth":  h.cfg.FinalityDepth,
		"quorum":          quorum,
		"validators":      validatorViews(registered),
		"validator_count": len(registered),
	}
	eligible := make([]map[string]interface{}, 0, len(registered))
	for _, v := range registered {
		if v.Eligible {
			eligible = append(eligible, validatorView(v))
		}
	}
	resp["eligible"] = eligible
	resp["eligible_count"] = len(eligible)

	if selectErr != nil {
		resp["selected"] = []string{}
		resp["note"] = selectErr.Error()
	} else {
		resp["selected"] = selected
	}
	if quorumErr != nil {
		resp["quorum_error"] = quorumErr.Error()
	}
	return c.JSON(http.StatusOK, resp)
}

// localValidators is the no-registry read: one standing for this node, and the
// selection shortfall named when that standing alone is below MinValidators.
func (h *ChainHandlers) localValidators(c echo.Context) error {
	standings := []chain.NodeStanding{
		{NodeID: h.node.NodeID(), Reputation: 100.0, Online: true},
	}
	selected, err := chain.SelectValidators(standings, h.cfg.MaxValidators, h.cfg)

	eligible := make([]map[string]interface{}, 0, len(standings))
	for _, s := range standings {
		eligible = append(eligible, map[string]interface{}{
			"node_id":    s.NodeID,
			"reputation": s.Reputation,
			"online":     s.Online,
		})
	}

	resp := map[string]interface{}{
		"min_validators": h.cfg.MinValidators,
		"max_validators": h.cfg.MaxValidators,
		"min_reputation": h.cfg.MinReputation,
		"eligible":       eligible,
		"eligible_count": len(eligible),
	}
	if err != nil {
		resp["selected"] = []string{}
		resp["note"] = err.Error()
	} else {
		resp["selected"] = selected
	}
	return c.JSON(http.StatusOK, resp)
}

// validatorView prints one registered validator: identity, stake, reputation,
// status and the reason the eligibility rule refuses it when it refuses it.
func validatorView(v validators.Validator) map[string]interface{} {
	return map[string]interface{}{
		"validator_id":      v.ID,
		"public_key":        v.PublicKey,
		"wallet_address":    v.WalletAddress,
		"node_id":           v.NodeID,
		"staked_base_units": v.StakedBaseUnits,
		"staked_aev":        formatAEV(v.StakedBaseUnits),
		"reputation":        v.Reputation,
		"online":            v.Online,
		"eligible":          v.Eligible,
		"reason":            v.Reason,
	}
}

func validatorViews(list []validators.Validator) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		out = append(out, validatorView(v))
	}
	return out
}

// Emission reports issuance progress against the 21,000,000 AEV cap at the
// current tip. Issued-so-far sums the block subsidies from height 1 to the
// tip using the same function the emission tests grade.
func (h *ChainHandlers) Emission(c echo.Context) error {
	tipHeight, _ := h.node.TipAndFinalized()

	epoch, epochErr := emission.EpochAtHeight(tipHeight)
	period, periodErr := emission.HalvingPeriod(epoch)
	epochPool, poolErr := emission.EpochPoolBaseUnits(epoch)

	var issued int64
	for height := int64(1); height <= tipHeight; height++ {
		s, err := emission.BlockSubsidyAtHeight(height)
		if err != nil {
			continue
		}
		issued += s
	}
	remaining := emission.CapBaseUnits - issued

	resp := map[string]interface{}{
		"cap_base_units":     emission.CapBaseUnits,
		"cap_aev":            formatAEV(emission.CapBaseUnits),
		"issued_base_units":  issued,
		"issued_aev":         formatAEV(issued),
		"remaining_base_units": remaining,
		"remaining_aev":        formatAEV(remaining),
		"tip_height":         tipHeight,
		"epoch":              epoch,
		"halving_period":     period,
		"epoch_pool_base":    epochPool,
		"epoch_blocks":       emission.EpochBlocks,
		"halving_epochs":     emission.HalvingEpochs,
	}
	if epochErr != nil {
		resp["epoch_error"] = epochErr.Error()
	}
	if periodErr != nil {
		resp["period_error"] = periodErr.Error()
	}
	if poolErr != nil {
		resp["pool_error"] = poolErr.Error()
	}
	return c.JSON(http.StatusOK, resp)
}

// internalError reports a failure that is the node's own: the request was well
// formed and the node could not complete it. The caller's input is not the
// cause, so the status is 500 rather than 400.
func internalError(msg string, err error) error {
	return apis.NewApiError(http.StatusInternalServerError, msg, err)
}

func queryInt(c echo.Context, name string, def, lo, hi int) int {
	v := def
	if raw := c.QueryParam(name); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			v = parsed
		}
	}
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	return v
}

// formatAEV renders an integer base-unit count as a whole-AEV string at 6
// decimals. It is a count of units, never a price.
func formatAEV(baseUnits int64) string {
	if baseUnits < 0 {
		return "-" + formatAEV(-baseUnits)
	}
	whole := baseUnits / 1_000_000
	frac := baseUnits % 1_000_000
	return strconv.FormatInt(whole, 10) + "." + pad6(frac)
}

func pad6(v int64) string {
	s := strconv.FormatInt(v, 10)
	for len(s) < 6 {
		s = "0" + s
	}
	return s
}