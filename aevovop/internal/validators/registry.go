// Package validators holds the AevQoin validator set and the eligibility rule
// that decides who may cast a block vote. The set is read from the
// validator_keys collection (public material only), the stake weight from the
// stakes collection, and the reputation and status from the network registry
// collection. Nothing here asserts a validator into existence: a validator is
// eligible when it is registered, holds an active stake at or above the
// staking minimum, and its network registry node is online at or above the
// reputation floor.
package validators

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/validatorstore"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Collection names the three collections the registry reads and the one it
// writes.
const (
	// KeysCollection holds the validator set: one row per validator identity.
	KeysCollection = "validator_keys"
	// StakesCollection holds stake rows; an active stake is one with no
	// unstaked_at and slashed false, the same reading StakingManager uses.
	StakesCollection = "stakes"
	// NodesCollection is the network registry: reputation score and status.
	NodesCollection = "neurosymbolic_nodes"
	// StatusOnline is the only node status that votes.
	StatusOnline = "online"
)

// Validator is one registered validator identity with the figures the
// eligibility rule reads.
type Validator struct {
	ID              string  `json:"validator_id"`
	PublicKey       string  `json:"public_key"`
	WalletAddress   string  `json:"wallet_address"`
	NodeID          string  `json:"node_id"`
	StakedBaseUnits int64   `json:"staked_base_units"`
	Reputation      float64 `json:"reputation"`
	Online          bool    `json:"online"`
	Eligible        bool    `json:"eligible"`
	Reason          string  `json:"reason,omitempty"`
}

// Registry reads the validator set from a running PocketBase app.
type Registry struct {
	app      *pocketbase.PocketBase
	cfg      chain.ChainConfig
	minStake int64
}

// NewRegistry builds a registry over the app with the reference chain
// configuration and the configured staking minimum.
func NewRegistry(app *pocketbase.PocketBase) *Registry {
	return NewRegistryWithConfig(app, chain.DefaultConfig(), rewards.DefaultRewardConfig().MinimumStake)
}

// NewRegistryWithConfig builds a registry over the app with an explicit chain
// configuration and stake minimum.
func NewRegistryWithConfig(app *pocketbase.PocketBase, cfg chain.ChainConfig, minStake int64) *Registry {
	return &Registry{app: app, cfg: cfg, minStake: minStake}
}

// Config returns the chain configuration the eligibility rule reads.
func (r *Registry) Config() chain.ChainConfig { return r.cfg }

// MinimumStake returns the stake floor a validator must hold, in base units.
func (r *Registry) MinimumStake() int64 { return r.minStake }

// Create inserts one validator row. A validator id or a public key that is
// already present is refused here, before the save: the collection's unique
// indexes are not enforced on this dao write path, the same measurement the
// chain store records.
func (r *Registry) Create(ctx context.Context, v Validator) (Validator, error) {
	if v.ID == "" || v.PublicKey == "" || v.WalletAddress == "" {
		return Validator{}, fmt.Errorf("validator id, public key and wallet address are required")
	}
	if want := validatorstore.ValidatorID(v.PublicKey); want != v.ID {
		return Validator{}, fmt.Errorf("validator id %s does not derive from public key %s (want %s)", v.ID, v.PublicKey, want)
	}
	if want := walletstore.DeriveAddress(v.PublicKey); want != v.WalletAddress {
		return Validator{}, fmt.Errorf("wallet address %s does not derive from public key %s (want %s)", v.WalletAddress, v.PublicKey, want)
	}

	existing, err := r.app.Dao().FindFirstRecordByFilter(KeysCollection, "validator_id = {:id}",
		map[string]interface{}{"id": v.ID})
	if err == nil && existing != nil {
		return Validator{}, fmt.Errorf("validator %s is already registered", v.ID)
	}
	existing, err = r.app.Dao().FindFirstRecordByFilter(KeysCollection, "public_key = {:key}",
		map[string]interface{}{"key": v.PublicKey})
	if err == nil && existing != nil {
		return Validator{}, fmt.Errorf("public key %s is already registered as validator %s", v.PublicKey, existing.GetString("validator_id"))
	}

	collection, err := r.app.Dao().FindCollectionByNameOrId(KeysCollection)
	if err != nil {
		return Validator{}, fmt.Errorf("validator_keys collection missing: %w", err)
	}
	record := models.NewRecord(collection)
	record.Set("validator_id", v.ID)
	record.Set("public_key", v.PublicKey)
	record.Set("wallet_address", v.WalletAddress)
	record.Set("node_id", v.NodeID)
	record.Set("created_at", time.Now().UTC())
	if err := r.app.Dao().SaveRecord(record); err != nil {
		return Validator{}, fmt.Errorf("storing validator %s: %w", v.ID, err)
	}

	return v, nil
}

// List returns every registered validator with its stake, reputation, status
// and eligibility, ordered by validator id.
func (r *Registry) List(ctx context.Context) ([]Validator, error) {
	records, err := r.app.Dao().FindRecordsByFilter(KeysCollection, "validator_id != ''", "validator_id", 0, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("reading validator_keys: %w", err)
	}

	out := make([]Validator, 0, len(records))
	for _, rec := range records {
		v := Validator{
			ID:            rec.GetString("validator_id"),
			PublicKey:     rec.GetString("public_key"),
			WalletAddress: rec.GetString("wallet_address"),
			NodeID:        rec.GetString("node_id"),
		}
		staked, err := r.stakedBase(ctx, v.WalletAddress)
		if err != nil {
			return nil, err
		}
		v.StakedBaseUnits = staked
		reputation, status, registered := r.nodeStanding(ctx, v.NodeID)
		v.Reputation = reputation
		v.Online = registered && status == StatusOnline
		v.Eligible, v.Reason = r.checkEligibility(v, staked, status, registered)
		out = append(out, v)
	}
	return out, nil
}

// Eligible returns the registered validators the rule admits to voting.
func (r *Registry) Eligible(ctx context.Context) ([]Validator, error) {
	all, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Validator, 0, len(all))
	for _, v := range all {
		if v.Eligible {
			out = append(out, v)
		}
	}
	return out, nil
}

// Standings returns the eligible validators as chain standings, ordered by
// validator id. SelectValidators orders them by reputation.
func (r *Registry) Standings(ctx context.Context) ([]chain.NodeStanding, error) {
	eligible, err := r.Eligible(ctx)
	if err != nil {
		return nil, err
	}
	return standingsOf(eligible), nil
}

// standingsOf converts the eligible validators into the standing rows
// SelectValidators orders. ProducerSchedule reads the same conversion, so the
// selection order and the producer schedule cannot drift apart.
func standingsOf(eligible []Validator) []chain.NodeStanding {
	standings := make([]chain.NodeStanding, 0, len(eligible))
	for _, v := range eligible {
		standings = append(standings, chain.NodeStanding{
			NodeID:     v.ID,
			Reputation: v.Reputation,
			Online:     v.Online,
		})
	}
	return standings
}

// Select returns the validator ids Proof-of-Coherence selects for a height.
func (r *Registry) Select(ctx context.Context, want int) ([]string, error) {
	standings, err := r.Standings(ctx)
	if err != nil {
		return nil, err
	}
	return chain.SelectValidators(standings, want, r.cfg)
}

// ProducerSchedule returns the wallet addresses of the validators
// Proof-of-Coherence selects, in selection order: the eligible validators
// ordered by reputation descending and validator id, the order
// chain.SelectValidators applies. The address at index (height-1)%len(schedule)
// produces the block at that height, so every machine holding the same eligible
// set names the same producer for every height. An empty schedule means no
// validator is eligible and the producer rule does not apply, which is the same
// reading ProducerAllowed makes.
func (r *Registry) ProducerSchedule(ctx context.Context) ([]string, error) {
	eligible, err := r.Eligible(ctx)
	if err != nil {
		return nil, err
	}
	if len(eligible) == 0 {
		return nil, nil
	}

	addresses := make(map[string]string, len(eligible))
	for _, v := range eligible {
		addresses[v.ID] = v.WalletAddress
	}

	selected, err := chain.SelectValidators(standingsOf(eligible), len(eligible), r.cfg)
	if err != nil {
		return nil, err
	}

	schedule := make([]string, 0, len(selected))
	for _, id := range selected {
		address, ok := addresses[id]
		if !ok {
			return nil, fmt.Errorf("selected validator %s holds no wallet address in the eligible set", id)
		}
		schedule = append(schedule, address)
	}
	return schedule, nil
}

// Quorum returns the number of verified approvals a block needs: the smallest
// count strictly greater than two thirds of the eligible validators, and zero
// when no validator is eligible.
func (r *Registry) Quorum(ctx context.Context) (int, error) {
	eligible, err := r.Eligible(ctx)
	if err != nil {
		return 0, err
	}
	n := len(eligible)
	if n == 0 {
		return 0, nil
	}
	return (2*n)/3 + 1, nil
}

// AuthorizeVote reports whether a vote is from an eligible validator: its
// public key must belong to a registered validator, the validator id must be
// that key's derivation, and the validator must be eligible to vote. The
// signature itself is verified by chain.AddVotes; this is the set membership.
func (r *Registry) AuthorizeVote(ctx context.Context, vote chain.BlockVote) error {
	if vote.PublicKey == "" || vote.ValidatorID == "" {
		return fmt.Errorf("vote is missing a validator id or public key")
	}
	if want := validatorstore.ValidatorID(vote.PublicKey); want != vote.ValidatorID {
		return fmt.Errorf("validator id %s does not derive from public key %s (want %s)", vote.ValidatorID, vote.PublicKey, want)
	}

	rec, err := r.app.Dao().FindFirstRecordByFilter(KeysCollection, "public_key = {:key}",
		map[string]interface{}{"key": vote.PublicKey})
	if err != nil || rec == nil {
		return fmt.Errorf("vote from %s: public key is not a registered validator", vote.ValidatorID)
	}

	wallet := rec.GetString("wallet_address")
	staked, err := r.stakedBase(ctx, wallet)
	if err != nil {
		return err
	}
	reputation, status, registered := r.nodeStanding(ctx, rec.GetString("node_id"))
	v := Validator{
		ID:            vote.ValidatorID,
		PublicKey:     vote.PublicKey,
		WalletAddress: wallet,
		NodeID:        rec.GetString("node_id"),
		Reputation:    reputation,
	}
	if eligible, reason := r.checkEligibility(v, staked, status, registered); !eligible {
		return fmt.Errorf("vote from %s refused: %s", vote.ValidatorID, reason)
	}
	return nil
}

// DefaultReputation is the score a freshly registered validator starts at, the
// same starting score the network registry gives a node it registers. Nothing
// in this package raises or lowers it: reputation and status belong to the
// network registry collection, and eligibility reads whatever is stored there.
const DefaultReputation = 50.0

// EnsureNetworkNode writes the network registry row a validator's reputation
// and status are read from. The row's node_id is the validator id, so one key
// always maps to one row. An existing row is left untouched, so registering a
// key twice never resets a score an operator has changed.
func (r *Registry) EnsureNetworkNode(ctx context.Context, v Validator, endpoint string) error {
	if _, _, registered := r.nodeStanding(ctx, v.NodeID); registered {
		return nil
	}

	collection, err := r.app.Dao().FindCollectionByNameOrId(NodesCollection)
	if err != nil {
		return fmt.Errorf("network registry collection missing: %w", err)
	}
	record := models.NewRecord(collection)
	capabilities, err := json.Marshal([]string{"block_vote"})
	if err != nil {
		return fmt.Errorf("encoding validator capabilities: %w", err)
	}
	metadata, err := json.Marshal(map[string]string{"validator_id": v.ID})
	if err != nil {
		return fmt.Errorf("encoding validator metadata: %w", err)
	}

	now := time.Now()
	record.Set("node_id", v.NodeID)
	record.Set("node_type", "validator")
	record.Set("public_key", v.PublicKey)
	record.Set("endpoint", endpoint)
	record.Set("capabilities", string(capabilities))
	record.Set("metadata", string(metadata))
	record.Set("reputation_score", DefaultReputation)
	record.Set("total_validations", 0)
	record.Set("successful_validations", 0)
	record.Set("rewards_earned", 0)
	record.Set("status", StatusOnline)
	record.Set("last_heartbeat", now)
	if err := r.app.Dao().SaveRecord(record); err != nil {
		return fmt.Errorf("writing the network registry row for %s: %w", v.ID, err)
	}
	return nil
}

// ProducerAllowed reports whether a block from an address may join the chain.
// With no eligible validator the rule does not apply and every producer is
// allowed, so a node that has not registered validators behaves as it did
// before. Otherwise the address must be the wallet address of an eligible
// validator.
func (r *Registry) ProducerAllowed(ctx context.Context, address string) (bool, error) {
	eligible, err := r.Eligible(ctx)
	if err != nil {
		return false, err
	}
	if len(eligible) == 0 {
		return true, nil
	}
	for _, v := range eligible {
		if v.WalletAddress == address {
			return true, nil
		}
	}
	return false, nil
}

// checkEligibility applies the rule in order and names the first part that
// fails: a registered network node, online status, the reputation floor and the
// stake minimum.
func (r *Registry) checkEligibility(v Validator, staked int64, status string, registered bool) (bool, string) {
	if !registered {
		return false, "no network registry node for this validator"
	}
	if status != StatusOnline {
		return false, fmt.Sprintf("network registry status is %q, want %q", status, StatusOnline)
	}
	if v.Reputation < r.cfg.MinReputation {
		return false, fmt.Sprintf("reputation %g is below the eligibility floor %g", v.Reputation, r.cfg.MinReputation)
	}
	if staked < r.minStake {
		return false, fmt.Sprintf("active stake %d base units is below the minimum %d", staked, r.minStake)
	}
	return true, ""
}

// stakedBase sums the active stake of one wallet address. An active stake is
// the reading StakingManager uses: no unstaked_at and not slashed.
func (r *Registry) stakedBase(ctx context.Context, walletAddress string) (int64, error) {
	rows, err := r.activeStakes(ctx, walletAddress)
	if err != nil {
		return 0, err
	}
	total := int64(0)
	for _, row := range rows {
		total += row.Amount
	}
	return total, nil
}

// activeStakes reads the stake rows that make up one wallet's stake weight, in
// the same order and under the same filter stakedBase sums. ExportPublic reads
// these rows, so the set a machine exports carries the figures the eligibility
// rule reads and not a second copy of them.
func (r *Registry) activeStakes(ctx context.Context, walletAddress string) ([]PublicStakeRow, error) {
	if walletAddress == "" {
		return nil, nil
	}
	records, err := r.app.Dao().FindRecordsByFilter(StakesCollection,
		"wallet_address = {:addr} && unstaked_at = '' && slashed = false",
		"-created", 0, 0, map[string]interface{}{"addr": walletAddress})
	if err != nil {
		return nil, fmt.Errorf("reading stakes for %s: %w", walletAddress, err)
	}
	rows := make([]PublicStakeRow, 0, len(records))
	for _, rec := range records {
		amount, err := rewards.RecordInt64(rec, "amount")
		if err != nil {
			return nil, fmt.Errorf("stake amount for %s: %w", walletAddress, err)
		}
		rows = append(rows, PublicStakeRow{
			StakeID:       rec.GetString("stake_id"),
			NodeID:        rec.GetString("node_id"),
			WalletAddress: rec.GetString("wallet_address"),
			Amount:        amount,
			Currency:      rec.GetString("currency"),
			StartedAt:     rec.GetDateTime("started_at").Time(),
			LockedUntil:   rec.GetDateTime("locked_until").Time(),
		})
	}
	return rows, nil
}

// nodeStandingRow is one network registry row as the eligibility rule reads it.
type nodeStandingRow struct {
	reputation float64
	status     string
	endpoint   string
	registered bool
}

// nodeStanding reads the network registry row a validator is registered under.
// It returns the reputation score, the status and whether a row exists at all.
func (r *Registry) nodeStanding(ctx context.Context, nodeID string) (float64, string, bool) {
	row := r.readNodeStanding(ctx, nodeID)
	return row.reputation, row.status, row.registered
}

// readNodeStanding reads the same row nodeStanding reports, carrying the endpoint
// ExportPublic writes into the payload.
func (r *Registry) readNodeStanding(ctx context.Context, nodeID string) nodeStandingRow {
	if nodeID == "" {
		return nodeStandingRow{}
	}
	rec, err := r.app.Dao().FindFirstRecordByFilter(NodesCollection, "node_id = {:id}",
		map[string]interface{}{"id": nodeID})
	if err != nil || rec == nil {
		return nodeStandingRow{}
	}
	return nodeStandingRow{
		reputation: rec.GetFloat("reputation_score"),
		status:     rec.GetString("status"),
		endpoint:   rec.GetString("endpoint"),
		registered: true,
	}
}
