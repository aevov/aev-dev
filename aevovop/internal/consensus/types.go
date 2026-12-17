package consensus

import "time"

// ConsensusRound represents a consensus round
type ConsensusRound struct {
	ID            string                 `json:"id"`
	Type          ConsensusType          `json:"type"`
	Subject       string                 `json:"subject"` // What we're validating (pattern_id, chunk_id, etc)
	SubjectType   string                 `json:"subject_type"`
	SubjectData   map[string]interface{} `json:"subject_data"`
	Status        RoundStatus            `json:"status"`
	InitiatedBy   string                 `json:"initiated_by"`
	Validators    []string               `json:"validators"` // Node IDs
	Votes         []*Vote                `json:"votes"`
	Result        *ConsensusResult       `json:"result,omitempty"`
	Threshold     float64                `json:"threshold"` // Required agreement (0.0-1.0)
	Timeout       time.Duration          `json:"timeout"`
	CreatedAt     time.Time              `json:"created_at"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
	ExpiresAt     time.Time              `json:"expires_at"`
}

// ConsensusType represents the type of consensus
type ConsensusType string

const (
	ConsensusTypePatternValidation ConsensusType = "pattern_validation"
	ConsensusTypeChunkIntegrity    ConsensusType = "chunk_integrity"
	ConsensusTypeNodeReputation    ConsensusType = "node_reputation"
	ConsensusTypeModelApproval     ConsensusType = "model_approval"
	ConsensusTypeRewardDistribution ConsensusType = "reward_distribution"
)

// RoundStatus represents the status of a consensus round
type RoundStatus string

const (
	RoundStatusPending    RoundStatus = "pending"
	RoundStatusActive     RoundStatus = "active"
	RoundStatusCompleted  RoundStatus = "completed"
	RoundStatusFailed     RoundStatus = "failed"
	RoundStatusExpired    RoundStatus = "expired"
)

// Vote represents a validator's vote
type Vote struct {
	RoundID     string                 `json:"round_id"`
	ValidatorID string                 `json:"validator_id"`
	Decision    VoteDecision           `json:"decision"`
	Confidence  float64                `json:"confidence"` // 0.0-1.0
	Reasoning   string                 `json:"reasoning,omitempty"`
	Evidence    map[string]interface{} `json:"evidence,omitempty"`
	Signature   string                 `json:"signature"`  // BIP-340, hex
	PublicKey   string                 `json:"public_key"` // x-only, hex
	Timestamp   time.Time              `json:"timestamp"`
	Weight      float64                `json:"weight"` // Based on reputation
}

// VoteDecision represents a vote decision
type VoteDecision string

const (
	VoteApprove VoteDecision = "approve"
	VoteReject  VoteDecision = "reject"
	VoteAbstain VoteDecision = "abstain"
)

// ConsensusResult represents the result of a consensus round
type ConsensusResult struct {
	RoundID         string       `json:"round_id"`
	Decision        VoteDecision `json:"decision"`
	Confidence      float64      `json:"confidence"`
	TotalVotes      int          `json:"total_votes"`
	ApproveVotes    int          `json:"approve_votes"`
	RejectVotes     int          `json:"reject_votes"`
	AbstainVotes    int          `json:"abstain_votes"`
	WeightedApprove float64      `json:"weighted_approve"`
	WeightedReject  float64      `json:"weighted_reject"`
	Achieved        bool         `json:"achieved"`
	Unanimous       bool         `json:"unanimous"`
	CompletedAt     time.Time    `json:"completed_at"`
}

// InitiateRequest represents a request to initiate consensus
type InitiateRequest struct {
	Type        ConsensusType          `json:"type"`
	Subject     string                 `json:"subject"`
	SubjectType string                 `json:"subject_type"`
	SubjectData map[string]interface{} `json:"subject_data"`
	Validators  []string               `json:"validators,omitempty"`  // Optional specific validators
	Threshold   float64                `json:"threshold,omitempty"`   // Default 0.66 (2/3)
	Timeout     int                    `json:"timeout,omitempty"`     // Seconds, default 300
	InitiatedBy string                 `json:"initiated_by,omitempty"` // User ID of initiator
}

// VoteRequest represents a request to submit a vote. The vote is signed by
// the validator: Signature and PublicKey carry a BIP-340 signature over the
// canonical vote payload, which the engine verifies before recording.
type VoteRequest struct {
	RoundID    string                 `json:"round_id"`
	Decision   VoteDecision           `json:"decision"`
	Confidence float64                `json:"confidence"`
	Reasoning  string                 `json:"reasoning,omitempty"`
	Evidence   map[string]interface{} `json:"evidence,omitempty"`
	Signature  string                 `json:"signature"`
	PublicKey  string                 `json:"public_key"`
}

// ConsensusConfig represents consensus configuration
type ConsensusConfig struct {
	MinValidators     int           // Minimum validators required
	MaxValidators     int           // Maximum validators per round
	DefaultThreshold  float64       // Default consensus threshold (0.66 = 2/3)
	DefaultTimeout    time.Duration // Default round timeout
	ReputationWeight  bool          // Whether to weight votes by reputation
	ByzantineTolerance int          // Byzantine fault tolerance (f)
}

// ValidationStrategy represents different validation strategies
type ValidationStrategy string

const (
	StrategyMajority    ValidationStrategy = "majority"     // Simple majority (>50%)
	StrategySupermajority ValidationStrategy = "supermajority" // 2/3 majority
	StrategyUnanimous   ValidationStrategy = "unanimous"    // 100% agreement
	StrategyWeighted    ValidationStrategy = "weighted"     // Reputation-weighted
	StrategyBFT         ValidationStrategy = "bft"         // Byzantine fault tolerant
)
