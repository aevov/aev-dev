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

// Distribute distributes rewards to nodes.
//
// A reward id that names no pending row is skipped without an error: the request
// asks for a distribution of rows, and a row that is already distributed or does
// not exist has nothing to credit. Every other failure is counted and named in
// Errors, including a credit that landed and a row that could not be marked, so
// a caller can tell a refused distribution from one that moved money.
func (d *Distributor) Distribute(ctx context.Context, req *DistributionRequest) (*DistributionResponse, error) {
	batchID := req.BatchID
	if batchID == "" {
		batchID = d.generateBatchID()
	}

	// Collect rewards to distribute
	pending := make([]*Reward, 0)

	// Get rewards by IDs if specified
	if len(req.RewardIDs) > 0 {
		for _, distributionID := range req.RewardIDs {
			reward, err := d.getPendingReward(ctx, distributionID)
			if err != nil {
				continue
			}
			pending = append(pending, reward)
		}
	} else if len(req.NodeIDs) > 0 {
		// Get pending rewards for specified nodes
		for _, nodeID := range req.NodeIDs {
			nodeRewards, err := d.getPendingRewards(ctx, nodeID)
			if err != nil {
				return nil, fmt.Errorf("failed to read pending rewards for %s: %w", nodeID, err)
			}
			pending = append(pending, nodeRewards...)
		}
	}

	if len(pending) == 0 {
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

	for _, reward := range pending {
		tx, err := d.distributeReward(ctx, reward, batchID)
		if err != nil {
			failCount++
			errors = append(errors, fmt.Sprintf("reward %s failed: %s", reward.ID, err.Error()))
			continue
		}

		now := time.Now()
		if err := d.markDistributed(ctx, reward, tx.ID, now); err != nil {
			// The transaction is confirmed and the wallet is credited, so the
			// credit stands. The row stays pending and the failure is reported
			// with the money already moved, because a later distribution would
			// credit the wallet a second time.
			failCount++
			errors = append(errors, fmt.Sprintf("reward %s credited but not marked distributed: %s", reward.ID, err.Error()))
			continue
		}

		reward.DistributedAt = &now
		reward.TransactionID = tx.ID

		successCount++
		totalAmount += reward.Amount
		transactions = append(transactions, tx)
	}

	return &DistributionResponse{
		BatchID:           batchID,
		TotalAmount:       totalAmount,
		TotalRewards:      len(pending),
		SuccessfulRewards: successCount,
		FailedRewards:     failCount,
		Transactions:      transactions,
		Errors:            errors,
	}, nil
}

// distributeReward distributes a single reward
func (d *Distributor) distributeReward(ctx context.Context, reward *Reward, batchID string) (*Transaction, error) {
	if reward.Amount <= 0 {
		return nil, fmt.Errorf("reward %s carries a non-positive amount: %d base units", reward.ID, reward.Amount)
	}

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

// getPendingReward reads one reward row by its distribution id and refuses a row
// that is not pending. The key is distribution_id because that is the column
// StoreReward writes and the column the caller holds; reward_id is not a column
// of the collection, so a read of it fails in the filter resolver.
func (d *Distributor) getPendingReward(ctx context.Context, distributionID string) (*Reward, error) {
	record, err := d.app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"distribution_id = {:distributionID} && status = 'pending'",
		map[string]interface{}{"distributionID": distributionID},
	)

	if err != nil {
		return nil, fmt.Errorf("reward not found: %w", err)
	}

	return recordToReward(record)
}

// getPendingRewards retrieves pending rewards for a node. Pending is the status
// column, not an empty distributed_at: a row carries its state in one place, so
// a read of the state cannot disagree with a write of it.
func (d *Distributor) getPendingRewards(ctx context.Context, nodeID string) ([]*Reward, error) {
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && status = 'pending'",
		"-calculated_at",
		100,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get pending rewards: %w", err)
	}

	return rewardsFromRecords(records)
}

// getAllPendingRewards retrieves all pending rewards
func (d *Distributor) getAllPendingRewards(ctx context.Context) ([]*Reward, error) {
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"status = 'pending'",
		"-calculated_at",
		1000,
		0,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get pending rewards: %w", err)
	}

	return rewardsFromRecords(records)
}

func rewardsFromRecords(records []*models.Record) ([]*Reward, error) {
	rewards := make([]*Reward, 0, len(records))
	for _, record := range records {
		reward, err := recordToReward(record)
		if err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}
	return rewards, nil
}

// markDistributed moves a reward row out of pending. It writes the status the
// pending reads select on, the distributed_at timestamp the history range reads,
// and the transaction id that names the credit, all keyed on distribution_id.
func (d *Distributor) markDistributed(ctx context.Context, reward *Reward, transactionID string, at time.Time) error {
	record, err := d.app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"distribution_id = {:distributionID}",
		map[string]interface{}{"distributionID": reward.ID},
	)

	if err != nil {
		return fmt.Errorf("reward not found: %w", err)
	}

	record.Set("status", "distributed")
	record.Set("distributed_at", dbTime(at))
	record.Set("transaction_id", transactionID)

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

	// Get rewards in date range. The range reads distributed_at, which only a
	// distributed row carries: a pending row holds the empty string, and the
	// empty string sorts below every timestamp, so it falls outside both bounds.
	// The comparison values carry the same UTC layout as the stored values,
	// because the column stores text and the comparison is on that text.
	records, err := d.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && distributed_at >= {:startDate} && distributed_at <= {:endDate}",
		"-distributed_at",
		limit,
		0,
		map[string]interface{}{
			"nodeID":    nodeID,
			"startDate": dbTime(startDate),
			"endDate":   dbTime(endDate),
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
		reward, err := recordToReward(record)
		if err != nil {
			return nil, fmt.Errorf("failed to get reward history: %w", err)
		}

		totalRewards += reward.Amount
		rewardsByType[reward.Type] += reward.Amount

		if i == 0 {
			lastReward = reward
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
