package rewards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// TransactionManager manages AevCoin transactions
type TransactionManager struct {
	app           *pocketbase.PocketBase
	walletManager *WalletManager
	config        *RewardConfig
}

// NewTransactionManager creates a new transaction manager
func NewTransactionManager(app *pocketbase.PocketBase, walletManager *WalletManager, config *RewardConfig) *TransactionManager {
	if config == nil {
		config = DefaultRewardConfig()
	}

	return &TransactionManager{
		app:           app,
		walletManager: walletManager,
		config:        config,
	}
}

// CreateTransaction creates a new transaction with an amount in base units
func (tm *TransactionManager) CreateTransaction(ctx context.Context, txType TransactionType, from, to string, amount int64, metadata map[string]interface{}) (*Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("invalid transaction amount: %s", ToAEVString(amount))
	}

	// Calculate fee
	fee := tm.calculateFee(amount, txType)

	// Create transaction
	tx := &Transaction{
		ID:        tm.generateTransactionID(from, to, amount),
		Type:      txType,
		From:      from,
		To:        to,
		Amount:    amount,
		Currency:  "AEV",
		Status:    TransactionStatusPending,
		Hash:      "",
		Fee:       fee,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}

	// Generate hash
	tx.Hash = tm.generateTransactionHash(tx)

	// Store transaction
	if err := tm.storeTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to store transaction: %w", err)
	}

	return tx, nil
}

// ConfirmTransaction confirms a pending transaction
func (tm *TransactionManager) ConfirmTransaction(ctx context.Context, transactionID string) error {
	tx, err := tm.GetTransaction(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	if tx.Status != TransactionStatusPending {
		return fmt.Errorf("transaction is not pending: %s", tx.Status)
	}

	// Execute the transaction based on type
	switch tx.Type {
	case TransactionTypeTransfer:
		if err := tm.executeTransfer(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	case TransactionTypeReward:
		if err := tm.executeReward(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	case TransactionTypeStake:
		if err := tm.executeStake(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	case TransactionTypeUnstake:
		if err := tm.executeUnstake(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	case TransactionTypePenalty:
		if err := tm.executePenalty(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	case TransactionTypeBonus:
		if err := tm.executeBonus(ctx, tx); err != nil {
			return tm.failTransaction(ctx, transactionID, err.Error())
		}

	default:
		return fmt.Errorf("unknown transaction type: %s", tx.Type)
	}

	// Update transaction status
	now := time.Now()
	return tm.updateTransactionStatus(ctx, transactionID, TransactionStatusConfirmed, &now, "")
}

// GetTransaction retrieves a transaction by ID
func (tm *TransactionManager) GetTransaction(ctx context.Context, transactionID string) (*Transaction, error) {
	record, err := tm.app.Dao().FindFirstRecordByFilter(
		"transactions",
		"transaction_id = {:transactionID}",
		map[string]interface{}{"transactionID": transactionID},
	)

	if err != nil {
		return nil, fmt.Errorf("transaction not found: %w", err)
	}

	return tm.recordToTransaction(record), nil
}

// GetTransactionsByWallet retrieves transactions for a wallet
func (tm *TransactionManager) GetTransactionsByWallet(ctx context.Context, address string, limit, offset int) ([]*Transaction, error) {
	return tm.walletManager.GetTransactionHistory(ctx, address, limit, offset)
}

// executeTransfer executes a transfer transaction
func (tm *TransactionManager) executeTransfer(ctx context.Context, tx *Transaction) error {
	// Transfer amount + fee from sender to receiver
	if err := tm.walletManager.TransferBalance(ctx, tx.From, tx.To, tx.Amount); err != nil {
		return err
	}

	// Deduct fee from sender
	if tx.Fee > 0 {
		if err := tm.walletManager.UpdateBalance(ctx, tx.From, -tx.Fee, false); err != nil {
			// Rollback transfer
			tm.walletManager.TransferBalance(ctx, tx.To, tx.From, tx.Amount)
			return err
		}
	}

	return nil
}

// executeReward executes a reward transaction
func (tm *TransactionManager) executeReward(ctx context.Context, tx *Transaction) error {
	// Credit reward to recipient
	return tm.walletManager.UpdateBalance(ctx, tx.To, tx.Amount, false)
}

// executeStake executes a stake transaction
func (tm *TransactionManager) executeStake(ctx context.Context, tx *Transaction) error {
	// Lock balance for staking
	if err := tm.walletManager.LockBalance(ctx, tx.From, tx.Amount); err != nil {
		return err
	}

	// Update staked balance
	return tm.walletManager.UpdateStakedBalance(ctx, tx.From, tx.Amount)
}

// executeUnstake executes an unstake transaction
func (tm *TransactionManager) executeUnstake(ctx context.Context, tx *Transaction) error {
	// Unlock balance
	if err := tm.walletManager.UnlockBalance(ctx, tx.From, tx.Amount); err != nil {
		return err
	}

	// Update staked balance
	return tm.walletManager.UpdateStakedBalance(ctx, tx.From, -tx.Amount)
}

// executePenalty executes a penalty transaction
func (tm *TransactionManager) executePenalty(ctx context.Context, tx *Transaction) error {
	// Deduct penalty from balance
	return tm.walletManager.UpdateBalance(ctx, tx.From, -tx.Amount, false)
}

// executeBonus executes a bonus transaction
func (tm *TransactionManager) executeBonus(ctx context.Context, tx *Transaction) error {
	// Credit bonus to recipient
	return tm.walletManager.UpdateBalance(ctx, tx.To, tx.Amount, false)
}

// calculateFee calculates transaction fee in base units
func (tm *TransactionManager) calculateFee(amount int64, txType TransactionType) int64 {
	// No fee for rewards, penalties, or bonuses
	if txType == TransactionTypeReward || txType == TransactionTypePenalty || txType == TransactionTypeBonus {
		return 0
	}

	fee := ScaleRound(amount, tm.config.TransferFeePercent)
	if fee < tm.config.MinimumTransferFee {
		fee = tm.config.MinimumTransferFee
	}

	return fee
}

// storeTransaction stores a transaction in the database
func (tm *TransactionManager) storeTransaction(ctx context.Context, tx *Transaction) error {
	collection, err := tm.app.Dao().FindCollectionByNameOrId("transactions")
	if err != nil {
		return fmt.Errorf("collection not found: %w", err)
	}

	record := models.NewRecord(collection)

	record.Set("transaction_id", tx.ID)
	record.Set("type", string(tx.Type))
	record.Set("from", tx.From)
	record.Set("to", tx.To)
	record.Set("amount", tx.Amount)
	record.Set("currency", tx.Currency)
	record.Set("status", string(tx.Status))
	record.Set("hash", tx.Hash)
	record.Set("block_height", tx.BlockHeight)
	record.Set("fee", tx.Fee)

	metadataJSON, _ := json.Marshal(tx.Metadata)
	record.Set("metadata", string(metadataJSON))

	return tm.app.Dao().SaveRecord(record)
}

// updateTransactionStatus updates transaction status
func (tm *TransactionManager) updateTransactionStatus(ctx context.Context, transactionID string, status TransactionStatus, confirmedAt *time.Time, failReason string) error {
	record, err := tm.app.Dao().FindFirstRecordByFilter(
		"transactions",
		"transaction_id = {:transactionID}",
		map[string]interface{}{"transactionID": transactionID},
	)

	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	record.Set("status", string(status))

	if confirmedAt != nil {
		record.Set("confirmed_at", confirmedAt.Format(time.RFC3339))
	}

	if failReason != "" {
		record.Set("fail_reason", failReason)
	}

	return tm.app.Dao().SaveRecord(record)
}

// failTransaction marks a transaction as failed
func (tm *TransactionManager) failTransaction(ctx context.Context, transactionID string, reason string) error {
	return tm.updateTransactionStatus(ctx, transactionID, TransactionStatusFailed, nil, reason)
}

// generateTransactionID generates a unique transaction ID
func (tm *TransactionManager) generateTransactionID(from, to string, amount int64) string {
	data := fmt.Sprintf("%s:%s:%d:%d", from, to, amount, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "tx_" + hex.EncodeToString(hash[:])[:16]
}

// generateTransactionHash generates a transaction hash
func (tm *TransactionManager) generateTransactionHash(tx *Transaction) string {
	data := fmt.Sprintf("%s:%s:%s:%s:%d:%d",
		tx.ID,
		string(tx.Type),
		tx.From,
		tx.To,
		tx.Amount,
		tx.CreatedAt.Unix(),
	)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// recordToTransaction converts a database record to a Transaction
func (tm *TransactionManager) recordToTransaction(record *models.Record) *Transaction {
	tx := &Transaction{
		ID:          record.GetString("transaction_id"),
		Type:        TransactionType(record.GetString("type")),
		From:        record.GetString("from"),
		To:          record.GetString("to"),
		Amount:      MustRecordInt64(record, "amount"),
		Currency:    record.GetString("currency"),
		Status:      TransactionStatus(record.GetString("status")),
		Hash:        record.GetString("hash"),
		BlockHeight: int64(record.GetInt("block_height")),
		Fee:         MustRecordInt64(record, "fee"),
		CreatedAt:   record.GetDateTime("created").Time(),
		FailReason:  record.GetString("fail_reason"),
	}

	confirmedAt := record.GetDateTime("confirmed_at")
	if !confirmedAt.IsZero() {
		t := confirmedAt.Time()
		tx.ConfirmedAt = &t
	}

	// Parse metadata
	metadataStr := record.GetString("metadata")
	if metadataStr != "" {
		var metadata map[string]interface{}
		if err := json.Unmarshal([]byte(metadataStr), &metadata); err == nil {
			tx.Metadata = metadata
		}
	}

	return tx
}

// GetPendingTransactions retrieves all pending transactions
func (tm *TransactionManager) GetPendingTransactions(ctx context.Context, limit int) ([]*Transaction, error) {
	if limit <= 0 {
		limit = 100
	}

	records, err := tm.app.Dao().FindRecordsByFilter(
		"transactions",
		"status = {:status}",
		"-created",
		limit,
		0,
		map[string]interface{}{"status": string(TransactionStatusPending)},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pending transactions: %w", err)
	}

	transactions := make([]*Transaction, len(records))
	for i, record := range records {
		transactions[i] = tm.recordToTransaction(record)
	}

	return transactions, nil
}
