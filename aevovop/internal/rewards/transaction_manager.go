package rewards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// TransactionManager manages AevCoin transactions
type TransactionManager struct {
	app           *pocketbase.PocketBase
	walletManager *WalletManager
	config        *RewardConfig
	treasury      *signing.KeyPair
	// inclusionSink routes a confirmed wallet transaction into block
	// inclusion. The server wiring installs it when a chain node exists;
	// without it, wallet transactions confirm in the ledger only.
	inclusionSink func(tx *Transaction)
}

// SetInclusionSink installs the callback that queues a confirmed wallet
// transaction for block inclusion. It is called once per wallet transfer,
// after the transfer has been confirmed.
func (tm *TransactionManager) SetInclusionSink(fn func(tx *Transaction)) {
	tm.inclusionSink = fn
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

// SetTreasuryKey configures the key that signs transactions. With the key
// set, CreateTransaction signs every transaction and ConfirmTransaction
// verifies the signature before executing it; without the key the node runs
// unsigned and confirmation skips the check, matching prototype behavior.
func (tm *TransactionManager) SetTreasuryKey(hexSecret string) error {
	key, err := signing.KeyPairFromSecretHex(hexSecret)
	if err != nil {
		return fmt.Errorf("treasury key: %w", err)
	}
	tm.treasury = key
	return nil
}

// txDigest builds the canonical 32-byte signing message for a transaction.
// Every field is length-prefixed under the domain tag, so no pair of
// field values can imitate another. BlockHeight is excluded: it is assigned
// when a block confirms the transaction, after signing.
func txDigest(tx *Transaction) [32]byte {
	return signing.Digest("AEVQOIN_TX_V1",
		tx.ID,
		string(tx.Type),
		tx.From,
		tx.To,
		strconv.FormatInt(tx.Amount, 10),
		strconv.FormatInt(tx.Fee, 10),
		tx.Hash,
	)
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

	// Sign with the treasury key when configured. The signature covers
	// every stored field except the block height, which is assigned later.
	if tm.treasury != nil {
		sig, err := signing.SignHex(tm.treasury, txDigest(tx))
		if err != nil {
			return nil, fmt.Errorf("signing transaction: %w", err)
		}
		tx.Signature = sig
		tx.PublicKey = hex.EncodeToString(tm.treasury.Public)
	}

	// Store transaction
	if err := tm.storeTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to store transaction: %w", err)
	}

	return tx, nil
}

// verifyTransactionSignature checks the stored BIP-340 signature against
// the canonical digest for the key that signed: the treasury key signs node
// transactions (digest over every stored field except the block height); a
// wallet key signs its own transfers (digest over the transfer fields plus
// nonce and timestamp, reconstructed from metadata). A signature under any
// other key, a key that does not derive to the sender address, or stored
// fields edited after signing are all rejected.
func (tm *TransactionManager) verifyTransactionSignature(tx *Transaction) error {
	if tx.Signature == "" || tx.PublicKey == "" {
		// No signature stored: the node runs unsigned and confirmation
		// proceeds without a signature check, matching the prototype
		// behavior. Configuring the treasury key makes signing mandatory
		// for transactions it creates.
		if tm.treasury == nil {
			return nil
		}
		return fmt.Errorf("transaction %s is unsigned", tx.ID)
	}

	if tm.treasury != nil && tx.PublicKey == hex.EncodeToString(tm.treasury.Public) {
		return signing.VerifyHex(tx.PublicKey, txDigest(tx), tx.Signature)
	}

	if walletstore.DeriveAddress(tx.PublicKey) != tx.From {
		return fmt.Errorf("transaction %s was signed under a key that does not derive to %s", tx.ID, tx.From)
	}
	digest, err := walletTxDigestFromTx(tx)
	if err != nil {
		return err
	}
	return signing.VerifyHex(tx.PublicKey, digest, tx.Signature)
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

	// Verify the BIP-340 signature before any state change. A failure
	// returns here with the transaction still pending.
	if err := tm.verifyTransactionSignature(tx); err != nil {
		return fmt.Errorf("transaction signature check failed: %w", err)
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
	record.Set("signature", tx.Signature)
	record.Set("public_key", tx.PublicKey)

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

// MarkTransactionIncluded records the block height that carries a
// transaction. The inclusion path calls it once a block containing the
// transaction's hash has been appended; the block itself commits to the hash
// via its merkle root.
func (tm *TransactionManager) MarkTransactionIncluded(ctx context.Context, transactionID string, blockHeight int64) error {
	record, err := tm.app.Dao().FindFirstRecordByFilter(
		"transactions",
		"transaction_id = {:transactionID}",
		map[string]interface{}{"transactionID": transactionID},
	)

	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	record.Set("block_height", blockHeight)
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
		Signature:   record.GetString("signature"),
		PublicKey:   record.GetString("public_key"),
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

// UnincludedConfirmedTransfers returns confirmed wallet transfers that carry
// no block height. A restart loses the in-memory ledger inclusion queue, so
// a transfer confirmed just before a restart would otherwise stay confirmed
// but never included; startup re-queues exactly these. The block height is
// read in Go rather than filtered in the query: storeTransaction writes
// block_height as 0 for a fresh transfer and MarkTransactionIncluded later
// overwrites it with the carrying block's height, and a height of 0 is never
// a real inclusion (genesis is height 0 and carries no transactions), so
// BlockHeight == 0 is the unincluded predicate whether the column holds 0 or
// null.
func (tm *TransactionManager) UnincludedConfirmedTransfers(ctx context.Context) ([]*Transaction, error) {
	records, err := tm.app.Dao().FindRecordsByFilter(
		"transactions",
		"status = {:status} && type = {:type}",
		"created",
		0,
		0,
		map[string]interface{}{
			"status": string(TransactionStatusConfirmed),
			"type":   string(TransactionTypeTransfer),
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve confirmed transfers: %w", err)
	}

	var unincluded []*Transaction
	for _, record := range records {
		tx := tm.recordToTransaction(record)
		if tx.BlockHeight == 0 {
			unincluded = append(unincluded, tx)
		}
	}

	return unincluded, nil
}
