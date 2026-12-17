package rewards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// StakingManager manages AevCoin staking
type StakingManager struct {
	app                *pocketbase.PocketBase
	walletManager      *WalletManager
	transactionManager *TransactionManager
	config             *RewardConfig
}

// NewStakingManager creates a new staking manager
func NewStakingManager(
	app *pocketbase.PocketBase,
	walletManager *WalletManager,
	transactionManager *TransactionManager,
	config *RewardConfig,
) *StakingManager {
	if config == nil {
		config = DefaultRewardConfig()
	}

	return &StakingManager{
		app:                app,
		walletManager:      walletManager,
		transactionManager: transactionManager,
		config:             config,
	}
}

// CreateStake creates a new stake
func (sm *StakingManager) CreateStake(ctx context.Context, req *StakeRequest) (*Stake, error) {
	// Validate amount
	if req.Amount < sm.config.MinimumStake {
		return nil, fmt.Errorf("stake amount %s below minimum %s", ToAEVString(req.Amount), ToAEVString(sm.config.MinimumStake))
	}

	// Validate lock period
	if req.LockDays < sm.config.MinStakeLockDays || req.LockDays > sm.config.MaxStakeLockDays {
		return nil, fmt.Errorf("lock period %d days must be between %d and %d",
			req.LockDays, sm.config.MinStakeLockDays, sm.config.MaxStakeLockDays)
	}

	// Get wallet
	wallet, err := sm.walletManager.GetWalletByAddress(ctx, req.WalletAddress)
	if err != nil {
		return nil, fmt.Errorf("wallet not found: %w", err)
	}

	// Check wallet belongs to node
	if wallet.NodeID != req.NodeID {
		return nil, fmt.Errorf("wallet does not belong to node")
	}

	// Check sufficient balance
	availableBalance := wallet.Balance - wallet.LockedBalance
	if availableBalance < req.Amount {
		return nil, fmt.Errorf("insufficient balance: have %s, need %s", ToAEVString(availableBalance), ToAEVString(req.Amount))
	}

	// Create transaction
	metadata := map[string]interface{}{
		"node_id":   req.NodeID,
		"lock_days": req.LockDays,
	}

	tx, err := sm.transactionManager.CreateTransaction(
		ctx,
		TransactionTypeStake,
		req.WalletAddress,
		req.WalletAddress,
		req.Amount,
		metadata,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Confirm transaction
	if err := sm.transactionManager.ConfirmTransaction(ctx, tx.ID); err != nil {
		return nil, fmt.Errorf("failed to confirm transaction: %w", err)
	}

	// Create stake record
	stake := &Stake{
		ID:            sm.generateStakeID(req.NodeID, req.Amount),
		NodeID:        req.NodeID,
		WalletAddress: req.WalletAddress,
		Amount:        req.Amount,
		Currency:      "AEV",
		LockedUntil:   time.Now().AddDate(0, 0, req.LockDays),
		StartedAt:     time.Now(),
		Slashed:       false,
	}

	// Store stake
	if err := sm.storeStake(ctx, stake); err != nil {
		return nil, fmt.Errorf("failed to store stake: %w", err)
	}

	return stake, nil
}

// Unstake removes a stake
func (sm *StakingManager) Unstake(ctx context.Context, req *UnstakeRequest) (*Transaction, error) {
	// Get stake
	stake, err := sm.GetStake(ctx, req.StakeID)
	if err != nil {
		return nil, fmt.Errorf("stake not found: %w", err)
	}

	// Verify node ownership
	if stake.NodeID != req.NodeID {
		return nil, fmt.Errorf("stake does not belong to node")
	}

	// Check if already unstaked
	if stake.UnstakedAt != nil {
		return nil, fmt.Errorf("stake already unstaked")
	}

	// Check if slashed
	if stake.Slashed {
		return nil, fmt.Errorf("cannot unstake slashed stake")
	}

	// Calculate penalty for early unstaking, in base units
	penalty := int64(0)
	now := time.Now()
	if now.Before(stake.LockedUntil) {
		penalty = ScaleRound(stake.Amount, sm.config.EarlyUnstakePenalty)
	}

	finalAmount := stake.Amount - penalty

	// Create transaction
	metadata := map[string]interface{}{
		"stake_id":      stake.ID,
		"penalty":       penalty,
		"early_unstake": now.Before(stake.LockedUntil),
	}

	tx, err := sm.transactionManager.CreateTransaction(
		ctx,
		TransactionTypeUnstake,
		stake.WalletAddress,
		stake.WalletAddress,
		finalAmount,
		metadata,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Confirm transaction
	if err := sm.transactionManager.ConfirmTransaction(ctx, tx.ID); err != nil {
		return nil, fmt.Errorf("failed to confirm transaction: %w", err)
	}

	// Update stake record
	unstakedAt := time.Now()
	stake.UnstakedAt = &unstakedAt

	if err := sm.updateStake(ctx, stake); err != nil {
		return nil, fmt.Errorf("failed to update stake: %w", err)
	}

	// Apply penalty if any
	if penalty > 0 {
		penaltyMetadata := map[string]interface{}{
			"stake_id": stake.ID,
			"reason":   "early_unstake",
		}

		sm.transactionManager.CreateTransaction(
			ctx,
			TransactionTypePenalty,
			stake.WalletAddress,
			"", // No recipient for penalties
			penalty,
			penaltyMetadata,
		)
	}

	return tx, nil
}

// SlashStake slashes a stake for malicious behavior
func (sm *StakingManager) SlashStake(ctx context.Context, stakeID string, slashPercent float64, reason string) error {
	if !sm.config.SlashingEnabled {
		return fmt.Errorf("slashing is disabled")
	}

	if slashPercent <= 0 || slashPercent > sm.config.MaxSlashPercent {
		return fmt.Errorf("slash percent %.2f must be between 0 and %.2f", slashPercent, sm.config.MaxSlashPercent)
	}

	// Get stake
	stake, err := sm.GetStake(ctx, stakeID)
	if err != nil {
		return fmt.Errorf("stake not found: %w", err)
	}

	// Check if already slashed
	if stake.Slashed {
		return fmt.Errorf("stake already slashed")
	}

	// Check if already unstaked
	if stake.UnstakedAt != nil {
		return fmt.Errorf("cannot slash unstaked stake")
	}

	// Calculate slash amount in base units
	slashAmount := ScaleRound(stake.Amount, slashPercent)

	// Update stake record
	stake.Slashed = true
	stake.SlashAmount = slashAmount
	stake.SlashReason = reason

	if err := sm.updateStake(ctx, stake); err != nil {
		return fmt.Errorf("failed to update stake: %w", err)
	}

	// Create penalty transaction
	metadata := map[string]interface{}{
		"stake_id":      stake.ID,
		"slash_percent": slashPercent,
		"reason":        reason,
	}

	tx, err := sm.transactionManager.CreateTransaction(
		ctx,
		TransactionTypePenalty,
		stake.WalletAddress,
		"", // No recipient for penalties
		slashAmount,
		metadata,
	)

	if err != nil {
		return fmt.Errorf("failed to create penalty transaction: %w", err)
	}

	// Confirm transaction
	if err := sm.transactionManager.ConfirmTransaction(ctx, tx.ID); err != nil {
		return fmt.Errorf("failed to confirm penalty transaction: %w", err)
	}

	// Deduct slashed amount from stake
	stake.Amount -= slashAmount

	return sm.updateStake(ctx, stake)
}

// GetStake retrieves a stake by ID
func (sm *StakingManager) GetStake(ctx context.Context, stakeID string) (*Stake, error) {
	record, err := sm.app.Dao().FindFirstRecordByFilter(
		"stakes",
		"stake_id = {:stakeID}",
		map[string]interface{}{"stakeID": stakeID},
	)

	if err != nil {
		return nil, fmt.Errorf("stake not found: %w", err)
	}

	return sm.recordToStake(record), nil
}

// GetNodeStakes retrieves all stakes for a node
func (sm *StakingManager) GetNodeStakes(ctx context.Context, nodeID string, includeUnstaked bool) ([]*Stake, error) {
	filter := "node_id = {:nodeID}"
	if !includeUnstaked {
		filter += " && unstaked_at = ''"
	}

	records, err := sm.app.Dao().FindRecordsByFilter(
		"stakes",
		filter,
		"-created",
		100,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get stakes: %w", err)
	}

	stakes := make([]*Stake, len(records))
	for i, record := range records {
		stakes[i] = sm.recordToStake(record)
	}

	return stakes, nil
}

// GetTotalStaked retrieves total staked amount for a node in base units
func (sm *StakingManager) GetTotalStaked(ctx context.Context, nodeID string) (int64, error) {
	stakes, err := sm.GetNodeStakes(ctx, nodeID, false)
	if err != nil {
		return 0, err
	}

	total := int64(0)
	for _, stake := range stakes {
		if !stake.Slashed {
			total += stake.Amount
		}
	}

	return total, nil
}

// storeStake stores a stake in the database
func (sm *StakingManager) storeStake(ctx context.Context, stake *Stake) error {
	collection, err := sm.app.Dao().FindCollectionByNameOrId("stakes")
	if err != nil {
		return fmt.Errorf("collection not found: %w", err)
	}

	record := models.NewRecord(collection)

	record.Set("stake_id", stake.ID)
	record.Set("node_id", stake.NodeID)
	record.Set("wallet_address", stake.WalletAddress)
	record.Set("amount", stake.Amount)
	record.Set("currency", stake.Currency)
	record.Set("locked_until", stake.LockedUntil.Format(time.RFC3339))
	record.Set("started_at", stake.StartedAt.Format(time.RFC3339))
	record.Set("slashed", stake.Slashed)
	record.Set("slash_amount", stake.SlashAmount)
	record.Set("slash_reason", stake.SlashReason)

	return sm.app.Dao().SaveRecord(record)
}

// updateStake updates a stake in the database
func (sm *StakingManager) updateStake(ctx context.Context, stake *Stake) error {
	record, err := sm.app.Dao().FindFirstRecordByFilter(
		"stakes",
		"stake_id = {:stakeID}",
		map[string]interface{}{"stakeID": stake.ID},
	)

	if err != nil {
		return fmt.Errorf("stake not found: %w", err)
	}

	record.Set("amount", stake.Amount)
	record.Set("slashed", stake.Slashed)
	record.Set("slash_amount", stake.SlashAmount)
	record.Set("slash_reason", stake.SlashReason)

	if stake.UnstakedAt != nil {
		record.Set("unstaked_at", stake.UnstakedAt.Format(time.RFC3339))
	}

	return sm.app.Dao().SaveRecord(record)
}

// recordToStake converts a database record to a Stake
func (sm *StakingManager) recordToStake(record *models.Record) *Stake {
	stake := &Stake{
		ID:            record.GetString("stake_id"),
		NodeID:        record.GetString("node_id"),
		WalletAddress: record.GetString("wallet_address"),
		Amount:        MustRecordInt64(record, "amount"),
		Currency:      record.GetString("currency"),
		LockedUntil:   record.GetDateTime("locked_until").Time(),
		StartedAt:     record.GetDateTime("started_at").Time(),
		Slashed:       record.GetBool("slashed"),
		SlashAmount:   MustRecordInt64(record, "slash_amount"),
		SlashReason:   record.GetString("slash_reason"),
	}

	unstakedAt := record.GetDateTime("unstaked_at")
	if !unstakedAt.IsZero() {
		t := unstakedAt.Time()
		stake.UnstakedAt = &t
	}

	return stake
}

// generateStakeID generates a unique stake ID
func (sm *StakingManager) generateStakeID(nodeID string, amount int64) string {
	data := fmt.Sprintf("%s:%d:%d", nodeID, amount, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "stake_" + hex.EncodeToString(hash[:])[:16]
}
