package handlers

import (
	"context"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
)

// RewardsHandlers contains all rewards-related HTTP handlers
type RewardsHandlers struct {
	calculator         *rewards.Calculator
	distributor        *rewards.Distributor
	walletManager      *rewards.WalletManager
	transactionManager *rewards.TransactionManager
	stakingManager     *rewards.StakingManager
}

// NewRewardsHandlers creates new rewards handlers
func NewRewardsHandlers(app *pocketbase.PocketBase) *RewardsHandlers {
	config := rewards.DefaultRewardConfig()
	calculator := rewards.NewCalculator(app, config)
	walletManager := rewards.NewWalletManager(app)
	transactionManager := rewards.NewTransactionManager(app, walletManager, config)
	// AEV_TREASURY_SECKEY is the 32-byte BIP-340 secret key, hex-encoded.
	// With it set, transactions are signed at creation and their signatures
	// verified at confirmation. An invalid value stops startup: a node that
	// silently ran unsigned under an operator's intended key would misreport
	// its own security state.
	if secret := os.Getenv("AEV_TREASURY_SECKEY"); secret != "" {
		if err := transactionManager.SetTreasuryKey(secret); err != nil {
			log.Fatalf("aevovop: AEV_TREASURY_SECKEY rejected: %v", err)
		}
	}
	stakingManager := rewards.NewStakingManager(app, walletManager, transactionManager, config)
	distributor := rewards.NewDistributor(app, calculator, walletManager, transactionManager)

	return &RewardsHandlers{
		calculator:         calculator,
		distributor:        distributor,
		walletManager:      walletManager,
		transactionManager: transactionManager,
		stakingManager:     stakingManager,
	}
}

// SetInclusionSink wires confirmed wallet transactions into the chain
// node's ledger inclusion queue, so each block that carries a transaction
// hash records the block height on the ledger row. A nil node disables the
// wiring: the ledger still confirms the transfer, it simply carries no block
// height.
func (h *RewardsHandlers) SetInclusionSink(node *p2p.Node) {
	if node == nil {
		return
	}
	h.transactionManager.SetInclusionSink(func(tx *rewards.Transaction) {
		raw, err := hex.DecodeString(tx.Hash)
		if err != nil || len(raw) != 32 {
			log.Printf("aevovop: transaction %s carries no 32-byte hash; block inclusion skipped", tx.ID)
			return
		}
		var hash [32]byte
		copy(hash[:], raw)
		node.AddLedgerTx(hash, func(height int64) {
			if err := h.transactionManager.MarkTransactionIncluded(context.Background(), tx.ID, height); err != nil {
				log.Printf("aevovop: marking transaction %s included at height %d: %v", tx.ID, height, err)
			}
		})
	})
}

// RequeueUnincludedTransfers pushes every confirmed wallet transfer that
// carries no block height onto the node's ledger inclusion queue. A restart
// rebuilds the chain from persisted blocks but the inclusion queue is
// in-memory, so a transfer confirmed moments before a restart would stay
// confirmed yet never join a block. This re-queues exactly those, and each
// mark closure records the carrying height once a block includes the
// transaction hash, the same recording SetInclusionSink installs for live
// transfers. A nil node leaves the ledger as-is.
func (h *RewardsHandlers) RequeueUnincludedTransfers(node *p2p.Node) {
	if node == nil {
		return
	}
	txs, err := h.transactionManager.UnincludedConfirmedTransfers(context.Background())
	if err != nil {
		log.Printf("aevovop: re-queue of unincluded transfers failed: %v", err)
		return
	}
	for _, tx := range txs {
		raw, err := hex.DecodeString(tx.Hash)
		if err != nil || len(raw) != 32 {
			log.Printf("aevovop: transaction %s carries no 32-byte hash; re-queue skipped", tx.ID)
			continue
		}
		var hash [32]byte
		copy(hash[:], raw)
		txID := tx.ID
		node.AddLedgerTx(hash, func(height int64) {
			if err := h.transactionManager.MarkTransactionIncluded(context.Background(), txID, height); err != nil {
				log.Printf("aevovop: marking transaction %s included at height %d: %v", txID, height, err)
			}
		})
	}
	if len(txs) > 0 {
		log.Printf("aevovop: re-queued %d confirmed transfer(s) for block inclusion after restart", len(txs))
	}
}

// CalculateReward calculates a reward for a node
func (h *RewardsHandlers) CalculateReward(c echo.Context) error {
	var req rewards.RewardCalculationRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	resp, err := h.calculator.Calculate(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to calculate reward", err)
	}

	// Store reward if eligible
	if resp.Eligible && resp.Reward != nil {
		if err := h.calculator.StoreReward(c.Request().Context(), resp.Reward); err != nil {
			return apis.NewBadRequestError("Failed to store reward", err)
		}
	}

	return c.JSON(http.StatusOK, resp)
}

// DistributeRewards distributes rewards to nodes
func (h *RewardsHandlers) DistributeRewards(c echo.Context) error {
	var req rewards.DistributionRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	resp, err := h.distributor.Distribute(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to distribute rewards", err)
	}

	return c.JSON(http.StatusOK, resp)
}

// AutoDistributeRewards automatically distributes all pending rewards
func (h *RewardsHandlers) AutoDistributeRewards(c echo.Context) error {
	resp, err := h.distributor.AutoDistribute(c.Request().Context())
	if err != nil {
		return apis.NewBadRequestError("Failed to auto-distribute rewards", err)
	}

	return c.JSON(http.StatusOK, resp)
}

// GetRewardHistory retrieves reward history for a node
func (h *RewardsHandlers) GetRewardHistory(c echo.Context) error {
	nodeID := c.PathParam("nodeID")
	period := c.QueryParam("period")
	if period == "" {
		period = "month"
	}

	history, err := h.distributor.GetRewardHistory(c.Request().Context(), nodeID, period, 100)
	if err != nil {
		return apis.NewNotFoundError("Failed to get reward history", err)
	}

	return c.JSON(http.StatusOK, history)
}

// CreateWallet creates a new AevCoin wallet
func (h *RewardsHandlers) CreateWallet(c echo.Context) error {
	var req struct {
		NodeID    string `json:"node_id"`
		PublicKey string `json:"public_key"`
	}

	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	wallet, err := h.walletManager.CreateWallet(c.Request().Context(), req.NodeID, req.PublicKey)
	if err != nil {
		return apis.NewBadRequestError("Failed to create wallet", err)
	}

	return c.JSON(http.StatusCreated, wallet)
}

// GetBalance retrieves wallet balance
func (h *RewardsHandlers) GetBalance(c echo.Context) error {
	address := c.PathParam("address")

	balance, err := h.walletManager.GetBalance(c.Request().Context(), address)
	if err != nil {
		return apis.NewNotFoundError("Wallet not found", err)
	}

	return c.JSON(http.StatusOK, balance)
}

// Transfer transfers AevCoin between wallets
func (h *RewardsHandlers) Transfer(c echo.Context) error {
	var req rewards.TransferRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	// Create transfer transaction
	tx, err := h.transactionManager.CreateTransaction(
		c.Request().Context(),
		rewards.TransactionTypeTransfer,
		req.From,
		req.To,
		req.Amount,
		req.Metadata,
	)

	if err != nil {
		return apis.NewBadRequestError("Failed to create transfer", err)
	}

	// Confirm transaction
	if err := h.transactionManager.ConfirmTransaction(c.Request().Context(), tx.ID); err != nil {
		return apis.NewBadRequestError("Failed to confirm transfer", err)
	}

	// Reload transaction
	tx, _ = h.transactionManager.GetTransaction(c.Request().Context(), tx.ID)

	return c.JSON(http.StatusOK, tx)
}

// TransferSigned broadcasts a wallet-signed transfer: the sender's BIP-340
// key authorizes the transfer, the node verifies the key derives to the
// sender address and the signature covers the transfer fields, then executes
// it. A replayed nonce, a tampered field or a mismatched key is refused.
func (h *RewardsHandlers) TransferSigned(c echo.Context) error {
	var req rewards.WalletTransferRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	tx, err := h.transactionManager.SubmitWalletTransfer(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Rejected transfer", err)
	}

	return c.JSON(http.StatusOK, tx)
}

// GetTransaction retrieves a transaction by ID
func (h *RewardsHandlers) GetTransaction(c echo.Context) error {
	transactionID := c.PathParam("id")

	tx, err := h.transactionManager.GetTransaction(c.Request().Context(), transactionID)
	if err != nil {
		return apis.NewNotFoundError("Transaction not found", err)
	}

	return c.JSON(http.StatusOK, tx)
}

// GetTransactionHistory retrieves transaction history for a wallet
func (h *RewardsHandlers) GetTransactionHistory(c echo.Context) error {
	address := c.PathParam("address")

	// Parse pagination parameters
	limit := 50
	offset := 0

	if l := c.QueryParam("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil {
			limit = parsedLimit
		}
	}

	if o := c.QueryParam("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil {
			offset = parsedOffset
		}
	}

	transactions, err := h.transactionManager.GetTransactionsByWallet(c.Request().Context(), address, limit, offset)
	if err != nil {
		return apis.NewNotFoundError("Failed to get transaction history", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"transactions": transactions,
		"limit":        limit,
		"offset":       offset,
	})
}

// CreateStake creates a new stake
func (h *RewardsHandlers) CreateStake(c echo.Context) error {
	var req rewards.StakeRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	stake, err := h.stakingManager.CreateStake(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to create stake", err)
	}

	return c.JSON(http.StatusCreated, stake)
}

// Unstake removes a stake
func (h *RewardsHandlers) Unstake(c echo.Context) error {
	var req rewards.UnstakeRequest
	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	tx, err := h.stakingManager.Unstake(c.Request().Context(), &req)
	if err != nil {
		return apis.NewBadRequestError("Failed to unstake", err)
	}

	return c.JSON(http.StatusOK, tx)
}

// GetStakes retrieves stakes for a node
func (h *RewardsHandlers) GetStakes(c echo.Context) error {
	nodeID := c.PathParam("nodeID")

	includeUnstaked := c.QueryParam("include_unstaked") == "true"

	stakes, err := h.stakingManager.GetNodeStakes(c.Request().Context(), nodeID, includeUnstaked)
	if err != nil {
		return apis.NewNotFoundError("Failed to get stakes", err)
	}

	// Get total staked
	totalStaked, _ := h.stakingManager.GetTotalStaked(c.Request().Context(), nodeID)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"stakes":       stakes,
		"total_staked": totalStaked,
	})
}

// GetStake retrieves a specific stake
func (h *RewardsHandlers) GetStake(c echo.Context) error {
	stakeID := c.PathParam("id")

	stake, err := h.stakingManager.GetStake(c.Request().Context(), stakeID)
	if err != nil {
		return apis.NewNotFoundError("Stake not found", err)
	}

	return c.JSON(http.StatusOK, stake)
}

// SlashStake slashes a stake for malicious behavior
func (h *RewardsHandlers) SlashStake(c echo.Context) error {
	stakeID := c.PathParam("id")

	var req struct {
		SlashPercent float64 `json:"slash_percent"`
		Reason       string  `json:"reason"`
	}

	if err := c.Bind(&req); err != nil {
		return apis.NewBadRequestError("Invalid request", err)
	}

	if err := h.stakingManager.SlashStake(c.Request().Context(), stakeID, req.SlashPercent, req.Reason); err != nil {
		return apis.NewBadRequestError("Failed to slash stake", err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":       "Stake slashed successfully",
		"stake_id":      stakeID,
		"slash_percent": req.SlashPercent,
	})
}
