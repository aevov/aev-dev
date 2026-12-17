package rewards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
)

// Distributor handles reward distribution
type Distributor struct {
	app                *pocketbase.PocketBase
	calculator         *Calculator
	walletManager      *WalletManager
	transactionManager *TransactionManager
}

// NewDistributor creates a new reward distributor
func NewDistributor(
	app *pocketbase.PocketBase,
	calculator *Calculator,
	walletManager *WalletManager,
	transactionManager *TransactionManager,
) *Distributor {
	return &Distributor{
		app:                app,
		calculator:         calculator,
		walletManager:      walletManager,
		transactionManager: transactionManager,
	}
}

// Distribute distributes rewards to nodes
func (d *Distributor) Distribute(ctx context.Context, req *DistributionRequest) (*DistributionResponse, error) {
	batchID := req.BatchID
	if batchID == "" {
		batchID = d.generateBatchID()
	}

	// Collect rewards to distribute
	rewards := make([]*Reward, 0)

	// Get rewards by IDs if specified
	if len(req.RewardIDs) > 0 {
		for _, rewardID := range req.RewardIDs {
			reward, err := d.getReward(ctx, rewardID)
			if err != nil {
				continue
			}
			if reward.DistributedAt == nil {
				rewards = append(rewards, reward)
			}
		}
	} else if len(req.NodeIDs) > 0 {
		// Get pending rewards for specified nodes
		for _, nodeID := range req.NodeIDs {
			nodeRewards, err := d.getPendingRewards(ctx, nodeID)
			if err != nil {
				continue
			}
			rewards = append(rewards, nodeRewards...)
		}
	}

	if len(rewards) == 0 {
		return &DistributionResponse{
			BatchID:           batchID,
			TotalAmount:       0,
			TotalRewards:      0,
			SuccessfulRewards: 0,
			FailedRewards:     0,
			Transactions:      []*Transaction{},
		}, nil
	}

	// Distribute each reward
	totalAmount := int64(0)
	successCount := 0
	failCount := 0
	transactions := make([]*Transaction, 0)
	errors := make([]string, 0)

	for _, reward := range rewards {
		tx, err := d.distributeReward(ctx, reward, batchID)
		if err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("Reward %s failed: %s", reward.ID, err.Error()))
			continue
		}

		successCount++
		totalAmount += reward.Amount
		transactions = append(transactions, tx)

		// Mark reward as distributed
		now := time.Now()
		reward.DistributedAt = &now
		reward.TransactionID = tx.ID
		d.updateReward(ctx, reward)
	}

	return &DistributionResponse{
		BatchID:           batchID,
		TotalAmount:       totalAmount,
		TotalRewards:      len(rewards),
		SuccessfulRewards: successCount,
		FailedRewards:     failCount,
		Transactions:      transactions,
		Errors:            errors,
	}, nil
}

// distributeReward distributes a single reward
func (d *Distributor) distributeReward(ctx context.Context, reward *Reward, batchID string) (*Transaction, error) {
	// Get node wallet
	wallet, err := d.walletManager.GetWalletByNodeID(ctx, reward.NodeID)
	if err != nil {
		return nil, fmt.Errorf("wallet not found for node %s: %w", reward.NodeID, err)
	}

	// Create transaction
	metadata := map[string]interface{}{
		"batch_id":    batchID,
		"reward_id":   reward.ID,
		"reward_type": string(reward.Type),
	}

	tx, err := d.transactionManager.CreateTransaction(
		ctx,
		TransactionTypeReward,
		"", // No sender for rewards
		wallet.Address,
		reward.Amount,
		metadata,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Confirm transaction immediately (auto-confirm for rewards)
	if err := d.transactionManager.ConfirmTransaction(ctx, tx.ID); err != nil {
		return nil, fmt.Errorf("failed to confirm transaction: %w", err)
	}

	// Reload transaction to get updated status
	tx, _ = d.transactionManager.GetTransaction(ctx, tx.ID)

	return tx, nil
}

// DistributeToNode distributes all pending rewards for a specific node
func (d *Distributor) DistributeToNode(ctx context.Context, nodeID string) (*DistributionResponse, error) {
	return d.Distribute(ctx, &DistributionRequest{
		NodeIDs: []string{nodeID},
		BatchID: d.generateBatchID(),
	})
}

// AutoDistribute automatically distributes all pending rewards
func (d *Distributor) AutoDistribute(ctx context.Context) (*DistributionResponse, error) {
	// Get all pending rewards
	rewards, err := d.getAllPendingRewards(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending rewards: %w", err)
	}

	if len(rewards) == 0 {
		return &DistributionResponse{
			BatchID:           d.generateBatchID(),
			TotalAmount:       0,
			TotalRewards:      0,
			SuccessfulRewards: 0,
			FailedRewards:     0,
			Transactions:      []*Transaction{},
		}, nil
	}

	// Extract reward IDs
	rewardIDs := make([]string, len(rewards))
	for i, reward := range rewards {
		rewardIDs[i] = reward.ID
	}

	return d.Distribute(ctx, &DistributionRequest{
		RewardIDs: rewardIDs,
		BatchID:   d.generateBatchID(),
	})
}

// getReward retrieves a reward by ID
func (d *Distributor) getReward(ctx context.Context, rewardID string) (*Reward, error) {
	record, err := d.app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"reward_id = {:rewardID}",
		map[string]interface{}{"rewardID": rewardID},
	)

	if err != nil {
		return nil, fmt.Errorf("reward not found: %w", err)
	}

	reward := &Reward{
		ID:            record.GetString("reward_id"),
		NodeID:        record.GetString("node_id"),
		Type:          RewardType(record.GetString("reward_type")),
		Amount:        MustRecordInt64(record, "amount"),
		Currency:      record.GetString("currency"),
		BaseAmount:    MustRecordInt64(record, "base_amount"),
		BonusAmount:   MustRecordInt64(record, "bonus_amount"),
		Multiplier:    record.GetFloat("multiplier"),
		CalculatedAt:  record.GetDateTime("calculated_at").Time(),
		TransactionID: record.GetString("transaction_id"),
	}

	distributedAt := record.GetDateTime("distributed_at")
	if !distributedAt.IsZero() {
		t := distributedAt.Time()
		reward.DistributedAt = &t
	}

	return reward, nil
}

// getPendingRewards retrieves pending rewards for a node
func (d *Distributor) getPendingRewards(ctx context.Context, nodeID string) ([]*Reward, error) {
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && distributed_at = ''",
		"-calculated_at",
		100,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get pending rewards: %w", err)
	}

	rewards := make([]*Reward, len(records))
	for i, record := range records {
		amount, err := RecordInt64(record, "amount")
		if err != nil {
			return nil, err
		}
		baseAmount, err := RecordInt64(record, "base_amount")
		if err != nil {
			return nil, err
		}
		bonusAmount, err := RecordInt64(record, "bonus_amount")
		if err != nil {
			return nil, err
		}

		rewards[i] = &Reward{
			ID:           record.GetString("reward_id"),
			NodeID:       record.GetString("node_id"),
			Type:         RewardType(record.GetString("reward_type")),
			Amount:       amount,
			Currency:     record.GetString("currency"),
			BaseAmount:   baseAmount,
			BonusAmount:  bonusAmount,
			Multiplier:   record.GetFloat("multiplier"),
			CalculatedAt: record.GetDateTime("calculated_at").Time(),
		}
	}

	return rewards, nil
}

// getAllPendingRewards retrieves all pending rewards
func (d *Distributor) getAllPendingRewards(ctx context.Context) ([]*Reward, error) {
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"distributed_at = ''",
		"-calculated_at",
		1000,
		0,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get pending rewards: %w", err)
	}

	rewards := make([]*Reward, len(records))
	for i, record := range records {
		amount, err := RecordInt64(record, "amount")
		if err != nil {
			return nil, err
		}
		baseAmount, err := RecordInt64(record, "base_amount")
		if err != nil {
			return nil, err
		}
		bonusAmount, err := RecordInt64(record, "bonus_amount")
		if err != nil {
			return nil, err
		}

		rewards[i] = &Reward{
			ID:           record.GetString("reward_id"),
			NodeID:       record.GetString("node_id"),
			Type:         RewardType(record.GetString("reward_type")),
			Amount:       amount,
			Currency:     record.GetString("currency"),
			BaseAmount:   baseAmount,
			BonusAmount:  bonusAmount,
			Multiplier:   record.GetFloat("multiplier"),
			CalculatedAt: record.GetDateTime("calculated_at").Time(),
		}
	}

	return rewards, nil
}

// updateReward updates a reward record
func (d *Distributor) updateReward(ctx context.Context, reward *Reward) error {
	record, err := d.app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"reward_id = {:rewardID}",
		map[string]interface{}{"rewardID": reward.ID},
	)

	if err != nil {
		return fmt.Errorf("reward not found: %w", err)
	}

	if reward.DistributedAt != nil {
		record.Set("distributed_at", reward.DistributedAt.Format(time.RFC3339))
	}

	if reward.TransactionID != "" {
		record.Set("transaction_id", reward.TransactionID)
	}

	return d.app.Dao().SaveRecord(record)
}

// generateBatchID generates a unique batch ID
func (d *Distributor) generateBatchID() string {
	data := fmt.Sprintf("batch:%d", time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "batch_" + hex.EncodeToString(hash[:])[:16]
}

// GetRewardHistory retrieves reward history for a node
func (d *Distributor) GetRewardHistory(ctx context.Context, nodeID string, period string, limit int) (*RewardHistory, error) {
	if limit <= 0 {
		limit = 100
	}

	// Calculate date range based on period
	endDate := time.Now()
	var startDate time.Time

	switch period {
	case "day":
		startDate = endDate.AddDate(0, 0, -1)
	case "week":
		startDate = endDate.AddDate(0, 0, -7)
	case "month":
		startDate = endDate.AddDate(0, -1, 0)
	case "year":
		startDate = endDate.AddDate(-1, 0, 0)
	default:
		startDate = endDate.AddDate(0, -1, 0) // Default to 1 month
	}

	// Get rewards in date range
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && distributed_at >= {:startDate} && distributed_at <= {:endDate}",
		"-distributed_at",
		limit,
		0,
		map[string]interface{}{
			"nodeID":    nodeID,
			"startDate": startDate.Format(time.RFC3339),
			"endDate":   endDate.Format(time.RFC3339),
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get reward history: %w", err)
	}

	// Calculate totals
	totalRewards := int64(0)
	rewardsByType := make(map[RewardType]int64)
	var lastReward *Reward

	for i, record := range records {
		amount := MustRecordInt64(record, "amount")
		rewardType := RewardType(record.GetString("reward_type"))

		totalRewards += amount
		rewardsByType[rewardType] += amount

		if i == 0 {
			lastReward = &Reward{
				ID:           record.GetString("reward_id"),
				NodeID:       record.GetString("node_id"),
				Type:         rewardType,
				Amount:       amount,
				Currency:     record.GetString("currency"),
				CalculatedAt: record.GetDateTime("calculated_at").Time(),
			}

			distributedAt := record.GetDateTime("distributed_at")
			if !distributedAt.IsZero() {
				t := distributedAt.Time()
				lastReward.DistributedAt = &t
			}
		}
	}

	return &RewardHistory{
		NodeID:        nodeID,
		TotalRewards:  totalRewards,
		RewardCount:   len(records),
		LastReward:    lastReward,
		RewardsByType: rewardsByType,
		Period:        period,
		StartDate:     startDate,
		EndDate:       endDate,
	}, nil
}
