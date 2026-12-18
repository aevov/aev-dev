package rewards

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aevov/aevovop/internal/walletstore"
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
	record.Set("balance", int64(0))
	record.Set("locked_balance", int64(0))
	record.Set("staked_balance", int64(0))
	record.Set("currency", "AEV")
	record.Set("public_key", publicKey)
	record.Set("last_nonce", "")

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

// UpdateBalance updates wallet balance in base units
func (wm *WalletManager) UpdateBalance(ctx context.Context, address string, amount int64, locked bool) error {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentBalance, err := RecordInt64(record, "balance")
	if err != nil {
		return err
	}
	currentLocked, err := RecordInt64(record, "locked_balance")
	if err != nil {
		return err
	}

	if locked {
		record.Set("locked_balance", currentLocked+amount)
	} else {
		// Check for sufficient balance if negative amount
		if amount < 0 && currentBalance < -amount {
			return fmt.Errorf("insufficient balance: have %s, need %s", ToAEVString(currentBalance), ToAEVString(-amount))
		}
		record.Set("balance", currentBalance+amount)
	}

	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// TransferBalance transfers balance between wallets in base units
func (wm *WalletManager) TransferBalance(ctx context.Context, from, to string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid transfer amount: %s", ToAEVString(amount))
	}

	// Get sender wallet
	fromWallet, err := wm.GetWalletByAddress(ctx, from)
	if err != nil {
		return fmt.Errorf("sender wallet not found: %w", err)
	}

	// Check sufficient balance
	if fromWallet.Balance < amount {
		return fmt.Errorf("insufficient balance: have %s, need %s", ToAEVString(fromWallet.Balance), ToAEVString(amount))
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

// LockBalance locks a portion of the balance in base units
func (wm *WalletManager) LockBalance(ctx context.Context, address string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid lock amount: %s", ToAEVString(amount))
	}

	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentBalance, err := RecordInt64(record, "balance")
	if err != nil {
		return err
	}
	currentLocked, err := RecordInt64(record, "locked_balance")
	if err != nil {
		return err
	}

	availableBalance := currentBalance - currentLocked

	if availableBalance < amount {
		return fmt.Errorf("insufficient available balance: have %s, need %s", ToAEVString(availableBalance), ToAEVString(amount))
	}

	record.Set("locked_balance", currentLocked+amount)
	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// UnlockBalance unlocks a portion of the locked balance in base units
func (wm *WalletManager) UnlockBalance(ctx context.Context, address string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid unlock amount: %s", ToAEVString(amount))
	}

	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentLocked, err := RecordInt64(record, "locked_balance")
	if err != nil {
		return err
	}

	if currentLocked < amount {
		return fmt.Errorf("insufficient locked balance: have %s, need %s", ToAEVString(currentLocked), ToAEVString(amount))
	}

	record.Set("locked_balance", currentLocked-amount)
	record.Set("last_activity_at", time.Now())

	return wm.app.Dao().SaveRecord(record)
}

// UpdateStakedBalance updates the staked balance in base units
func (wm *WalletManager) UpdateStakedBalance(ctx context.Context, address string, amount int64) error {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)

	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	currentStaked, err := RecordInt64(record, "staked_balance")
	if err != nil {
		return err
	}
	newStaked := currentStaked + amount

	if newStaked < 0 {
		return fmt.Errorf("invalid staked balance after update: %s", ToAEVString(newStaked))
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
	return walletstore.DeriveAddress(publicKey)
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
		Balance:        MustRecordInt64(record, "balance"),
		LockedBalance:  MustRecordInt64(record, "locked_balance"),
		StakedBalance:  MustRecordInt64(record, "staked_balance"),
		Currency:       record.GetString("currency"),
		PublicKey:      record.GetString("public_key"),
		LastNonce:      recordLastNonce(record),
		CreatedAt:      record.GetDateTime("created").Time(),
		LastActivityAt: record.GetDateTime("last_activity_at").Time(),
	}
}

// recordLastNonce reads the last accepted wallet-transfer nonce. The column
// is decimal text (a number column would round nanosecond-scale nonces). A
// wallet created before migration 1700000007 has no value; it behaves as if
// no nonce was ever accepted.
func recordLastNonce(record *models.Record) int64 {
	s := record.GetString("last_nonce")
	if s == "" {
		return 0
	}
	nonce, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return nonce
}

// UpdateLastNonce records the highest nonce accepted for a wallet so a
// replayed transfer request cannot reuse it.
func (wm *WalletManager) UpdateLastNonce(ctx context.Context, address string, nonce int64) error {
	record, err := wm.app.Dao().FindFirstRecordByFilter(
		"wallets",
		"address = {:address}",
		map[string]interface{}{"address": address},
	)
	if err != nil {
		return fmt.Errorf("wallet not found: %w", err)
	}

	if nonce > recordLastNonce(record) {
		record.Set("last_nonce", strconv.FormatInt(nonce, 10))
		record.Set("last_activity_at", time.Now())
		return wm.app.Dao().SaveRecord(record)
	}
	return nil
}

// recordToTransaction converts a database record to a Transaction
func (wm *WalletManager) recordToTransaction(record *models.Record) *Transaction {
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

	metadataStr := record.GetString("metadata")
	if metadataStr != "" {
		var metadata map[string]interface{}
		if err := json.Unmarshal([]byte(metadataStr), &metadata); err == nil {
			tx.Metadata = metadata
		}
	}

	return tx
}
