package consensus

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aevov/aevovop/internal/signing"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// Engine handles consensus operations
type Engine struct {
	app    *pocketbase.PocketBase
	config *ConsensusConfig
}

// NewEngine creates a new consensus engine
func NewEngine(app *pocketbase.PocketBase, config *ConsensusConfig) *Engine {
	if config == nil {
		config = DefaultConfig()
	}

	return &Engine{
		app:    app,
		config: config,
	}
}

// DefaultConfig returns default consensus configuration
func DefaultConfig() *ConsensusConfig {
	return &ConsensusConfig{
		MinValidators:      3,
		MaxValidators:      21,
		DefaultThreshold:   0.66, // 2/3 majority
		DefaultTimeout:     5 * time.Minute,
		ReputationWeight:   true,
		ByzantineTolerance: 1, // f=1, tolerates 1 Byzantine node
	}
}

// Initiate starts a new consensus round
func (e *Engine) Initiate(ctx context.Context, req *InitiateRequest) (*ConsensusRound, error) {
	// Generate round ID
	roundID := e.generateRoundID(req.Subject)

	// Set defaults
	threshold := req.Threshold
	if threshold == 0 {
		threshold = e.config.DefaultThreshold
	}

	timeout := time.Duration(req.Timeout) * time.Second
	if timeout == 0 {
		timeout = e.config.DefaultTimeout
	}

	// Select validators
	validators := req.Validators
	if len(validators) == 0 {
		selectedValidators, err := e.selectValidators(ctx, e.config.MinValidators)
		if err != nil {
			return nil, fmt.Errorf("failed to select validators: %w", err)
		}
		validators = selectedValidators
	}

	// Validate validator count
	if len(validators) < e.config.MinValidators {
		return nil, fmt.Errorf("insufficient validators: need %d, got %d", e.config.MinValidators, len(validators))
	}

	// Get initiator from request or default to system
	initiatedBy := req.InitiatedBy
	if initiatedBy == "" {
		initiatedBy = "system"
	}

	// Create consensus round
	round := &ConsensusRound{
		ID:          roundID,
		Type:        req.Type,
		Subject:     req.Subject,
		SubjectType: req.SubjectType,
		SubjectData: req.SubjectData,
		Status:      RoundStatusActive,
		InitiatedBy: initiatedBy,
		Validators:  validators,
		Votes:       []*Vote{},
		Threshold:   threshold,
		Timeout:     timeout,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(timeout),
	}

	// Store round in database
	if err := e.storeRound(ctx, round); err != nil {
		return nil, fmt.Errorf("failed to store round: %w", err)
	}

	return round, nil
}

// SubmitVote submits a vote for a consensus round
func (e *Engine) SubmitVote(ctx context.Context, req *VoteRequest, validatorID string) (*Vote, error) {
	// Get round
	round, err := e.getRound(ctx, req.RoundID)
	if err != nil {
		return nil, fmt.Errorf("round not found: %w", err)
	}

	// Check if round is active
	if round.Status != RoundStatusActive {
		return nil, fmt.Errorf("round is not active: %s", round.Status)
	}

	// Check if expired
	if time.Now().After(round.ExpiresAt) {
		round.Status = RoundStatusExpired
		e.storeRound(ctx, round)
		return nil, fmt.Errorf("round has expired")
	}

	// Check if validator is authorized
	authorized := false
	for _, vid := range round.Validators {
		if vid == validatorID {
			authorized = true
			break
		}
	}
	if !authorized {
		return nil, fmt.Errorf("validator not authorized for this round")
	}

	// Check if already voted
	for _, vote := range round.Votes {
		if vote.ValidatorID == validatorID {
			return nil, fmt.Errorf("validator has already voted")
		}
	}

	// Get validator reputation for weighting
	weight := 1.0
	if e.config.ReputationWeight {
		weight, _ = e.getValidatorWeight(ctx, validatorID)
	}

	// Verify the validator's BIP-340 signature over the canonical vote
	// payload before the vote is recorded. The payload excludes the
	// server-set timestamp; replay of the same signature into another round
	// is caught by the round ID inside the digest.
	if err := signing.VerifyHex(req.PublicKey, voteDigest(req.RoundID, validatorID, req.Decision, req.Confidence, req.Reasoning), req.Signature); err != nil {
		return nil, fmt.Errorf("vote signature check failed: %w", err)
	}

	// Create vote
	vote := &Vote{
		RoundID:     req.RoundID,
		ValidatorID: validatorID,
		Decision:    req.Decision,
		Confidence:  req.Confidence,
		Reasoning:   req.Reasoning,
		Evidence:    req.Evidence,
		Signature:   req.Signature,
		PublicKey:   req.PublicKey,
		Timestamp:   time.Now(),
		Weight:      weight,
	}

	// Add vote to round
	round.Votes = append(round.Votes, vote)

	// Store vote
	if err := e.storeVote(ctx, vote); err != nil {
		return nil, fmt.Errorf("failed to store vote: %w", err)
	}

	// Check if consensus reached
	result := e.calculateResult(round)
	if result.Achieved || len(round.Votes) == len(round.Validators) {
		round.Result = result
		round.Status = RoundStatusCompleted
		completedAt := time.Now()
		round.CompletedAt = &completedAt

		// Store updated round
		e.storeRound(ctx, round)
	} else {
		// Update round with new vote
		e.storeRound(ctx, round)
	}

	return vote, nil
}

// GetRound retrieves a consensus round
func (e *Engine) GetRound(ctx context.Context, roundID string) (*ConsensusRound, error) {
	return e.getRound(ctx, roundID)
}

// calculateResult calculates the consensus result
func (e *Engine) calculateResult(round *ConsensusRound) *ConsensusResult {
	totalVotes := len(round.Votes)
	approveVotes := 0
	rejectVotes := 0
	abstainVotes := 0
	weightedApprove := 0.0
	weightedReject := 0.0
	totalWeight := 0.0

	for _, vote := range round.Votes {
		totalWeight += vote.Weight

		switch vote.Decision {
		case VoteApprove:
			approveVotes++
			weightedApprove += vote.Weight * vote.Confidence
		case VoteReject:
			rejectVotes++
			weightedReject += vote.Weight * vote.Confidence
		case VoteAbstain:
			abstainVotes++
		}
	}

	// Calculate final decision
	decision := VoteReject
	confidence := 0.0
	achieved := false

	if e.config.ReputationWeight && totalWeight > 0 {
		// Weighted voting
		approveRatio := weightedApprove / totalWeight
		rejectRatio := weightedReject / totalWeight

		if approveRatio >= round.Threshold {
			decision = VoteApprove
			confidence = approveRatio
			achieved = true
		} else if rejectRatio >= round.Threshold {
			decision = VoteReject
			confidence = rejectRatio
			achieved = true
		}
	} else {
		// Simple voting
		approveRatio := float64(approveVotes) / float64(totalVotes)
		rejectRatio := float64(rejectVotes) / float64(totalVotes)

		if approveRatio >= round.Threshold {
			decision = VoteApprove
			confidence = approveRatio
			achieved = true
		} else if rejectRatio >= round.Threshold {
			decision = VoteReject
			confidence = rejectRatio
			achieved = true
		}
	}

	// Check if unanimous
	unanimous := (approveVotes == totalVotes && totalVotes > 0) ||
		(rejectVotes == totalVotes && totalVotes > 0)

	return &ConsensusResult{
		RoundID:         round.ID,
		Decision:        decision,
		Confidence:      confidence,
		TotalVotes:      totalVotes,
		ApproveVotes:    approveVotes,
		RejectVotes:     rejectVotes,
		AbstainVotes:    abstainVotes,
		WeightedApprove: weightedApprove,
		WeightedReject:  weightedReject,
		Achieved:        achieved,
		Unanimous:       unanimous,
		CompletedAt:     time.Now(),
	}
}

// selectValidators selects validators for a round
func (e *Engine) selectValidators(ctx context.Context, count int) ([]string, error) {
	// Query nodes with validation capability
	records, err := e.app.Dao().FindRecordsByFilter(
		"neurosymbolic_nodes",
		"status = 'online'",
		"-reputation_score",
		count,
		0,
	)

	if err != nil {
		return nil, err
	}

	validators := make([]string, 0, len(records))
	for _, record := range records {
		validators = append(validators, record.GetString("node_id"))
	}

	return validators, nil
}

// getValidatorWeight gets the weight for a validator based on reputation
func (e *Engine) getValidatorWeight(ctx context.Context, validatorID string) (float64, error) {
	record, err := e.app.Dao().FindFirstRecordByFilter(
		"neurosymbolic_nodes",
		"node_id = {:validatorID}",
		map[string]interface{}{"validatorID": validatorID},
	)

	if err != nil {
		return 1.0, err
	}

	reputation := record.GetFloat("reputation_score")
	if reputation == 0 {
		return 1.0, nil
	}

	// Normalize reputation (0-100) to weight (0.5-1.5)
	weight := 0.5 + (reputation / 100.0)
	return weight, nil
}

// generateRoundID generates a unique round ID
func (e *Engine) generateRoundID(subject string) string {
	data := fmt.Sprintf("%s_%d", subject, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

// voteDigest builds the canonical 32-byte signing message for a vote.
// Confidence is formatted with the shortest representation that round-trips
// (FormatFloat 'f', -1), so signing and verification compute the same bytes
// from the same value. The payload excludes the timestamp: the server sets
// it after verification, and the round ID inside the digest makes a
// signature from one round invalid in another.
func voteDigest(roundID, validatorID string, decision VoteDecision, confidence float64, reasoning string) [32]byte {
	return signing.Digest("AEVQOIN_VOTE_V1",
		roundID,
		validatorID,
		string(decision),
		strconv.FormatFloat(confidence, 'f', -1, 64),
		reasoning,
	)
}

// storeRound stores a consensus round in the database
func (e *Engine) storeRound(ctx context.Context, round *ConsensusRound) error {
	collection, err := e.app.Dao().FindCollectionByNameOrId("consensus_validations")
	if err != nil {
		return err
	}

	// Check if round exists
	existing, _ := e.app.Dao().FindFirstRecordByFilter(
		"consensus_validations",
		"validation_id = {:roundID}",
		map[string]interface{}{"roundID": round.ID},
	)

	var record *models.Record
	if existing != nil {
		record = existing
	} else {
		record = models.NewRecord(collection)
	}

	// validation_data stores the full round, including SubjectData
	validationDataJSON, _ := json.Marshal(round)

	record.Set("validation_id", round.ID)
	record.Set("validation_result", string(round.Status))

	confidence := 0.0
	if round.Result != nil {
		confidence = round.Result.Confidence
	}
	record.Set("confidence", confidence)
	record.Set("validation_data", string(validationDataJSON))
	record.Set("consensus_round", len(round.Votes))

	return e.app.Dao().SaveRecord(record)
}

// getRound retrieves a consensus round from the database
func (e *Engine) getRound(ctx context.Context, roundID string) (*ConsensusRound, error) {
	record, err := e.app.Dao().FindFirstRecordByFilter(
		"consensus_validations",
		"validation_id = {:roundID}",
		map[string]interface{}{"roundID": roundID},
	)

	if err != nil {
		return nil, err
	}

	// Parse validation data
	validationDataStr := record.GetString("validation_data")
	var round ConsensusRound
	if err := json.Unmarshal([]byte(validationDataStr), &round); err != nil {
		return nil, err
	}

	return &round, nil
}

// storeVote stores a vote in the database (optional, votes are part of round)
func (e *Engine) storeVote(ctx context.Context, vote *Vote) error {
	// Votes are stored as part of the round, but we could also store them separately
	// for faster lookups. For now, just return nil as they're stored in the round.
	return nil
}
