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

// WalletManager manages AevCoin wallets
type WalletManager struct {
	app *pocketbase.PocketBase
}

// NewWalletManager creates a new wallet manager
func NewWalletManager(app *pocketbase.PocketBase) *WalletManager {
	return &WalletManager{
		app: app,
	}
}

// CreateWallet creates a new wallet
func (wm *WalletManager) CreateWallet(ctx context.Context, nodeID, publicKey string) (*Wallet, error) {
	// Generate wallet address
	address := wm.generateAddress(publicKey)

	// Check if wallet already exists
	existing, _ := wm.GetWalletByAddress(ctx, address)
	if existing != nil {
		return existing, nil
	}

	collection, err := wm.app.Dao().FindCollectionByNameOrId("wallets")
	if err != nil {
		return nil, fmt.Errorf("collection not found: %w", err)
	}

	record := models.NewRecord(collection)

	walletID := wm.generateWalletID(address)
	record.Set("wallet_id", walletID)
	record.Set("address", address)
	record.Set("node_id", nodeID)
	record.Set("balance", 0.0)
	record.Set("locked_balance", 0.0)
	record.Set("staked_balance", 0.0)
	record.Set("currency", "AEV")
	record.Set("public_key", publicKey)

	if err := wm.app.Dao().SaveRecord(record); err != nil {
		return nil, fmt.Errorf("failed to save wallet: %w", err)
	}

	return &Wallet{
		ID:             walletID,
		Address:        address,
		NodeID:         nodeID,
		Balance:        0.0,
		LockedBalance:  0.0,
		StakedBalance:  0.0,
		Currency:       "AEV",
		PublicKey:      publicKey,
		CreatedAt:      time.Now(),
		LastActivityAt: time.Now(),
	}, nil
}

// GetWalletByAddress retrieves a wallet by address
func (wm *WalletManager) GetWalletByAddress(ctx context.Context, address string) (*Wallet, error) {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return nil, fmt.Errorf("wallet not found: %w", err)
	}

	return wm.recordToWallet(record), nil
}

// GetWalletByNodeID retrieves a wallet by node ID
func (wm *WalletManager) GetWalletByNodeID(ctx context.Context, nodeID string) (*Wallet, error) {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return nil, fmt.Errorf("wallet not found: %w", err)
	}

	return wm.recordToWallet(record), nil
}

// GetBalance retrieves wallet balance
func (wm *WalletManager) GetBalance(ctx context.Context, address string) (*BalanceResponse, error) {
	wallet, err := wm.GetWalletByAddress(ctx, address)
	if err != nil {
		return nil, err
	}

	availableBalance := wallet.Balance - wallet.LockedBalance

	return &BalanceResponse{
		Address:          address,
		Balance:          wallet.Balance,
		LockedBalance:    wallet.LockedBalance,
		StakedBalance:    wallet.StakedBalance,
		AvailableBalance: availableBalance,
		Currency:         wallet.Currency,
		LastUpdated:      wallet.LastActivityAt,
	}, nil
}

// UpdateBalance updates wallet balance
func (wm *WalletManager) UpdateBalance(ctx context.Context, address string, amount float64, locked bool) error {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentBalance := record.GetFloat("balance")
	currentLocked := record.GetFloat("locked_balance")

	if locked {
		record.Set("locked_balance", currentLocked+amount)
	} else {
		// Check for sufficient balance if negative amount
		if amount < 0 && currentBalance < -amount {
			return fmt.Errorf("insufficient balance: have %.2f, need %.2f", currentBalance, -amount)
		}
		record.Set("balance", currentBalance+amount)
	}

	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// TransferBalance transfers balance between wallets
func (wm *WalletManager) TransferBalance(ctx context.Context, from, to string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid transfer amount: %.2f", amount)
	}

	// Get sender wallet
	fromWallet, err := wm.GetWalletByAddress(ctx, from)
	if err != nil {
		return fmt.Errorf("sender wallet not found: %w", err)
	}

	// Check sufficient balance
	if fromWallet.Balance < amount {
		return fmt.Errorf("insufficient balance: have %.2f, need %.2f", fromWallet.Balance, amount)
	}

	// Deduct from sender
	if err := wm.UpdateBalance(ctx, from, -amount, false); err != nil {
		return fmt.Errorf("failed to deduct from sender: %w", err)
	}

	// Add to receiver
	if err := wm.UpdateBalance(ctx, to, amount, false); err != nil {
		// Rollback sender deduction
		wm.UpdateBalance(ctx, from, amount, false)
		return fmt.Errorf("failed to credit receiver: %w", err)
	}

	return nil
}

// LockBalance locks a portion of the balance
func (wm *WalletManager) LockBalance(ctx context.Context, address string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid lock amount: %.2f", amount)
	}

	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentBalance := record.GetFloat("balance")
	currentLocked := record.GetFloat("locked_balance")

	availableBalance := currentBalance - currentLocked

	if availableBalance < amount {
		return fmt.Errorf("insufficient available balance: have %.2f, need %.2f", availableBalance, amount)
	}

	record.Set("locked_balance", currentLocked+amount)
	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// UnlockBalance unlocks a portion of the locked balance
func (wm *WalletManager) UnlockBalance(ctx context.Context, address string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid unlock amount: %.2f", amount)
	}

	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentLocked := record.GetFloat("locked_balance")

	if currentLocked < amount {
		return fmt.Errorf("insufficient locked balance: have %.2f, need %.2f", currentLocked, amount)
	}

	record.Set("locked_balance", currentLocked-amount)
	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// UpdateStakedBalance updates the staked balance
func (wm *WalletManager) UpdateStakedBalance(ctx context.Context, address string, amount float64) error {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentStaked := record.GetFloat("staked_balance")
	newStaked := currentStaked + amount

	if newStaked < 0 {
		return fmt.Errorf("invalid staked balance after update: %.2f", newStaked)
	}

	record.Set("staked_balance", newStaked)
	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// GetTransactionHistory retrieves transaction history for a wallet
func (wm *WalletManager) GetTransactionHistory(ctx context.Context, address string, limit int, offset int) ([]*Transaction, error) {
	if limit <= 0 {
		limit = 50
	}

	records, err := wm.app.Dao().FindRecordsByFilter(
		"transactions",
		"from = {:address} || to = {:address}",
		"-created",
		limit,
		offset,
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve transactions: %w", err)
	}

	transactions := make([]*Transaction, len(records))
	for i, record := range records {
		transactions[i] = wm.recordToTransaction(record)
	}

	return transactions, nil
}

// generateAddress generates a wallet address from public key
func (wm *WalletManager) generateAddress(publicKey string) string {
	hash := sha256.Sum256([]byte(publicKey))
	return "AEV" + hex.EncodeToString(hash[:])[:40]
}

// generateWalletID generates a unique wallet ID
func (wm *WalletManager) generateWalletID(address string) string {
	hash := sha256.Sum256([]byte(address + time.Now().String()))
	return "wallet_" + hex.EncodeToString(hash[:])[:16]
}

// recordToWallet converts a database record to a Wallet
func (wm *WalletManager) recordToWallet(record *models.Record) *Wallet {
	return &Wallet{
		ID:             record.GetString("wallet_id"),
		Address:        record.GetString("address"),
		NodeID:         record.GetString("node_id"),
		Balance:        record.GetFloat("balance"),
		LockedBalance:  record.GetFloat("locked_balance"),
		StakedBalance:  record.GetFloat("staked_balance"),
		Currency:       record.GetString("currency"),
		PublicKey:      record.GetString("public_key"),
		CreatedAt:      record.GetDateTime("created").Time(),
		LastActivityAt: record.GetDateTime("last_activity_at").Time(),
	}
}

// recordToTransaction converts a database record to a Transaction
func (wm *WalletManager) recordToTransaction(record *models.Record) *Transaction {
	tx := &Transaction{
		ID:          record.GetString("transaction_id"),
		Type:        TransactionType(record.GetString("type")),
		From:        record.GetString("from"),
		To:          record.GetString("to"),
		Amount:      record.GetFloat("amount"),
		Currency:    record.GetString("currency"),
		Status:      TransactionStatus(record.GetString("status")),
		Hash:        record.GetString("hash"),
		BlockHeight: record.GetInt("block_height"),
		Fee:         record.GetFloat("fee"),
		CreatedAt:   record.GetDateTime("created").Time(),
		FailReason:  record.GetString("fail_reason"),
	}

	confirmedAt := record.GetDateTime("confirmed_at")
	if !confirmedAt.IsZero() {
		t := confirmedAt.Time()
		tx.ConfirmedAt = &t
	}

	return tx
}
