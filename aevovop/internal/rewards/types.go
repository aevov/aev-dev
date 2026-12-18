package rewards

import (
	"time"
)

// RewardType represents different types of rewards
type RewardType string

const (
	RewardTypeValidation         RewardType = "validation"
	RewardTypePatternSubmission  RewardType = "pattern_submission"
	RewardTypeStorageProvision   RewardType = "storage_provision"
	RewardTypeInferenceExecution RewardType = "inference_execution"
	RewardTypeUptime             RewardType = "uptime"
	RewardTypeReferral           RewardType = "referral"
	RewardTypeBonus              RewardType = "bonus"
	RewardTypePenalty            RewardType = "penalty"
)

// TransactionType represents different transaction types
type TransactionType string

const (
	TransactionTypeReward   TransactionType = "reward"
	TransactionTypeTransfer TransactionType = "transfer"
	TransactionTypeStake    TransactionType = "stake"
	TransactionTypeUnstake  TransactionType = "unstake"
	TransactionTypePenalty  TransactionType = "penalty"
	TransactionTypeBonus    TransactionType = "bonus"
)

// TransactionStatus represents transaction status
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusConfirmed TransactionStatus = "confirmed"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusCancelled TransactionStatus = "cancelled"
)

// Reward represents a reward calculation
type Reward struct {
	ID            string                 `json:"id"`
	NodeID        string                 `json:"node_id"`
	Type          RewardType             `json:"type"`
	Amount        int64                  `json:"amount"`
	Currency      string                 `json:"currency"` // AEV
	Factors       map[string]float64     `json:"factors"`
	Multiplier    float64                `json:"multiplier"`
	BaseAmount    int64                  `json:"base_amount"`
	BonusAmount   int64                  `json:"bonus_amount"`
	Metadata      map[string]interface{} `json:"metadata"`
	CalculatedAt  time.Time              `json:"calculated_at"`
	DistributedAt *time.Time             `json:"distributed_at,omitempty"`
	TransactionID string                 `json:"transaction_id,omitempty"`
}

// Transaction represents an AevCoin transaction
type Transaction struct {
	ID          string                 `json:"id"`
	Type        TransactionType        `json:"type"`
	From        string                 `json:"from,omitempty"`
	To          string                 `json:"to"`
	Amount      int64                  `json:"amount"`
	Currency    string                 `json:"currency"` // AEV
	Status      TransactionStatus      `json:"status"`
	Hash        string                 `json:"hash"`
	BlockHeight int64                  `json:"block_height,omitempty"`
	Fee         int64                  `json:"fee"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	ConfirmedAt *time.Time             `json:"confirmed_at,omitempty"`
	FailReason  string                 `json:"fail_reason,omitempty"`
	Signature   string                 `json:"signature,omitempty"`  // BIP-340, hex
	PublicKey   string                 `json:"public_key,omitempty"` // x-only, hex
}

// Wallet represents an AevCoin wallet
type Wallet struct {
	ID             string    `json:"id"`
	Address        string    `json:"address"`
	NodeID         string    `json:"node_id,omitempty"`
	Balance        int64     `json:"balance"`
	LockedBalance  int64     `json:"locked_balance"`
	StakedBalance  int64     `json:"staked_balance"`
	Currency       string    `json:"currency"` // AEV
	PublicKey      string    `json:"public_key"`
	LastNonce      int64     `json:"last_nonce"` // last accepted wallet-transfer nonce, replay defense
	CreatedAt      time.Time `json:"created_at"`
	LastActivityAt time.Time `json:"last_activity_at"`
}

// Stake represents a staking position
type Stake struct {
	ID            string     `json:"id"`
	NodeID        string     `json:"node_id"`
	WalletAddress string     `json:"wallet_address"`
	Amount        int64      `json:"amount"`
	Currency      string     `json:"currency"` // AEV
	LockedUntil   time.Time  `json:"locked_until"`
	StartedAt     time.Time  `json:"started_at"`
	UnstakedAt    *time.Time `json:"unstaked_at,omitempty"`
	Slashed       bool       `json:"slashed"`
	SlashAmount   int64      `json:"slash_amount,omitempty"`
	SlashReason   string     `json:"slash_reason,omitempty"`
}

// RewardCalculationRequest represents a request to calculate rewards
type RewardCalculationRequest struct {
	NodeID      string                 `json:"node_id"`
	Type        RewardType             `json:"type"`
	Metadata    map[string]interface{} `json:"metadata"`
	ContextData map[string]interface{} `json:"context_data"`
}

// RewardCalculationResponse represents the response from reward calculation
type RewardCalculationResponse struct {
	Reward       *Reward    `json:"reward"`
	Eligible     bool       `json:"eligible"`
	Reason       string     `json:"reason,omitempty"`
	NextEligible *time.Time `json:"next_eligible,omitempty"`
}

// DistributionRequest represents a request to distribute rewards
type DistributionRequest struct {
	RewardIDs []string `json:"reward_ids"`
	NodeIDs   []string `json:"node_ids,omitempty"`
	BatchID   string   `json:"batch_id,omitempty"`
}

// DistributionResponse represents the response from reward distribution
type DistributionResponse struct {
	BatchID           string         `json:"batch_id"`
	TotalAmount       int64          `json:"total_amount"`
	TotalRewards      int            `json:"total_rewards"`
	SuccessfulRewards int            `json:"successful_rewards"`
	FailedRewards     int            `json:"failed_rewards"`
	Transactions      []*Transaction `json:"transactions"`
	Errors            []string       `json:"errors,omitempty"`
}

// TransferRequest represents a request to transfer AevCoin
type TransferRequest struct {
	From     string                 `json:"from"`
	To       string                 `json:"to"`
	Amount   int64                  `json:"amount"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// StakeRequest represents a request to stake AevCoin
type StakeRequest struct {
	NodeID        string `json:"node_id"`
	WalletAddress string `json:"wallet_address"`
	Amount        int64  `json:"amount"`
	LockDays      int    `json:"lock_days"`
}

// UnstakeRequest represents a request to unstake AevCoin
type UnstakeRequest struct {
	StakeID string `json:"stake_id"`
	NodeID  string `json:"node_id"`
}

// BalanceResponse represents wallet balance information
type BalanceResponse struct {
	Address          string    `json:"address"`
	Balance          int64     `json:"balance"`
	LockedBalance    int64     `json:"locked_balance"`
	StakedBalance    int64     `json:"staked_balance"`
	AvailableBalance int64     `json:"available_balance"`
	Currency         string    `json:"currency"`
	LastUpdated      time.Time `json:"last_updated"`
}

// RewardHistory represents historical reward data
type RewardHistory struct {
	NodeID        string               `json:"node_id"`
	TotalRewards  int64                `json:"total_rewards"`
	RewardCount   int                  `json:"reward_count"`
	LastReward    *Reward              `json:"last_reward,omitempty"`
	RewardsByType map[RewardType]int64 `json:"rewards_by_type"`
	Period        string               `json:"period"`
	StartDate     time.Time            `json:"start_date"`
	EndDate       time.Time            `json:"end_date"`
}

// RewardConfig represents reward calculation configuration
type RewardConfig struct {
	// Base amounts for each reward type, in base units
	BaseRewards map[RewardType]int64 `json:"base_rewards"`

	// Multiplier based on reputation score
	ReputationMultipliers map[string]float64 `json:"reputation_multipliers"` // ranges: "0-39", "40-79", "80-100"

	// Quality multipliers for pattern/validation
	QualityMultipliers map[string]float64 `json:"quality_multipliers"` // ranges: "low", "medium", "high"

	// Minimum requirements
	MinimumStake      int64   `json:"minimum_stake"` // base units
	MinimumReputation float64 `json:"minimum_reputation"`

	// Cooldown periods (in seconds)
	RewardCooldowns map[RewardType]int `json:"reward_cooldowns"`

	// Transaction fees
	TransferFeePercent float64 `json:"transfer_fee_percent"`
	MinimumTransferFee int64   `json:"minimum_transfer_fee"` // base units

	// Staking parameters
	MinStakeLockDays    int     `json:"min_stake_lock_days"`
	MaxStakeLockDays    int     `json:"max_stake_lock_days"`
	EarlyUnstakePenalty float64 `json:"early_unstake_penalty"` // percentage

	// Slashing parameters
	SlashingEnabled bool    `json:"slashing_enabled"`
	MaxSlashPercent float64 `json:"max_slash_percent"`
}
