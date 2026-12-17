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

// Calculator handles reward calculations
type Calculator struct {
	app    *pocketbase.PocketBase
	config *RewardConfig
}

// NewCalculator creates a new reward calculator
func NewCalculator(app *pocketbase.PocketBase, config *RewardConfig) *Calculator {
	if config == nil {
		config = DefaultRewardConfig()
	}

	return &Calculator{
		app:    app,
		config: config,
	}
}

// DefaultRewardConfig returns default reward configuration
func DefaultRewardConfig() *RewardConfig {
	return &RewardConfig{
		BaseRewards: map[RewardType]int64{
			RewardTypeValidation:         10 * BaseUnitsPerAEV,
			RewardTypePatternSubmission:  5 * BaseUnitsPerAEV,
			RewardTypeStorageProvision:   2 * BaseUnitsPerAEV,
			RewardTypeInferenceExecution: 1 * BaseUnitsPerAEV,
			RewardTypeUptime:             500_000,
			RewardTypeReferral:           20 * BaseUnitsPerAEV,
			RewardTypeBonus:              0, // Variable
		},
		ReputationMultipliers: map[string]float64{
			"0-39":   0.5,
			"40-79":  1.0,
			"80-100": 1.5,
		},
		QualityMultipliers: map[string]float64{
			"low":    0.7,
			"medium": 1.0,
			"high":   1.3,
		},
		MinimumStake:      100 * BaseUnitsPerAEV,
		MinimumReputation: 30.0,
		RewardCooldowns: map[RewardType]int{
			RewardTypeValidation:         0,     // No cooldown
			RewardTypePatternSubmission:  3600,  // 1 hour
			RewardTypeStorageProvision:   86400, // 1 day
			RewardTypeInferenceExecution: 0,
			RewardTypeUptime:             86400, // 1 day
			RewardTypeReferral:           0,
		},
		TransferFeePercent:  0.01, // 1%
		MinimumTransferFee:  100_000,
		MinStakeLockDays:    7,
		MaxStakeLockDays:    365,
		EarlyUnstakePenalty: 0.1, // 10%
		SlashingEnabled:     true,
		MaxSlashPercent:     0.5, // 50%
	}
}

// Calculate calculates a reward based on the request
func (c *Calculator) Calculate(ctx context.Context, req *RewardCalculationRequest) (*RewardCalculationResponse, error) {
	// Check eligibility
	eligible, reason, nextEligible := c.checkEligibility(ctx, req)
	if !eligible {
		return &RewardCalculationResponse{
			Eligible:     false,
			Reason:       reason,
			NextEligible: nextEligible,
		}, nil
	}

	// Get base amount
	baseAmount, exists := c.config.BaseRewards[req.Type]
	if !exists {
		return nil, fmt.Errorf("unknown reward type: %s", req.Type)
	}

	// Calculate factors
	factors := make(map[string]float64)

	// Reputation multiplier
	reputationMultiplier := c.calculateReputationMultiplier(ctx, req.NodeID)
	factors["reputation"] = reputationMultiplier

	// Quality multiplier (if applicable)
	qualityMultiplier := 1.0
	if quality, ok := req.Metadata["quality"].(string); ok {
		if qm, exists := c.config.QualityMultipliers[quality]; exists {
			qualityMultiplier = qm
			factors["quality"] = qualityMultiplier
		}
	}

	// Difficulty multiplier (if applicable)
	difficultyMultiplier := 1.0
	if difficulty, ok := req.Metadata["difficulty"].(float64); ok {
		difficultyMultiplier = 1.0 + (difficulty * 0.5) // Up to 50% bonus for difficulty
		factors["difficulty"] = difficultyMultiplier
	}

	// Urgency multiplier (if applicable)
	urgencyMultiplier := 1.0
	if urgent, ok := req.Metadata["urgent"].(bool); ok && urgent {
		urgencyMultiplier = 1.2
		factors["urgency"] = urgencyMultiplier
	}

	// Stake bonus (if node has staked)
	stakeBonus := c.calculateStakeBonus(ctx, req.NodeID)
	factors["stake_bonus"] = stakeBonus

	// Calculate total multiplier
	totalMultiplier := reputationMultiplier * qualityMultiplier * difficultyMultiplier * urgencyMultiplier

	// Calculate final amount in base units; each rate application rounds to
	// the nearest base unit so no float residue survives into a balance.
	finalAmount := ScaleRound(baseAmount, totalMultiplier)
	bonusAmount := ScaleRound(finalAmount, stakeBonus)

	reward := &Reward{
		ID:           c.generateRewardID(req),
		NodeID:       req.NodeID,
		Type:         req.Type,
		Amount:       finalAmount + bonusAmount,
		Currency:     "AEV",
		Factors:      factors,
		Multiplier:   totalMultiplier,
		BaseAmount:   baseAmount,
		BonusAmount:  bonusAmount,
		Metadata:     req.Metadata,
		CalculatedAt: time.Now(),
	}

	return &RewardCalculationResponse{
		Reward:   reward,
		Eligible: true,
	}, nil
}

// checkEligibility checks if a node is eligible for a reward
func (c *Calculator) checkEligibility(ctx context.Context, req *RewardCalculationRequest) (bool, string, *time.Time) {
	// Check minimum reputation
	reputation := c.getNodeReputation(ctx, req.NodeID)
	if reputation < c.config.MinimumReputation {
		return false, fmt.Sprintf("reputation too low: %.1f (minimum: %.1f)", reputation, c.config.MinimumReputation), nil
	}

	// Check cooldown
	cooldown, exists := c.config.RewardCooldowns[req.Type]
	if exists && cooldown > 0 {
		lastReward, err := c.getLastReward(ctx, req.NodeID, req.Type)
		if err == nil && lastReward != nil {
			nextEligible := lastReward.CalculatedAt.Add(time.Duration(cooldown) * time.Second)
			if time.Now().Before(nextEligible) {
				return false, "cooldown period active", &nextEligible
			}
		}
	}

	// Check node status (not suspended)
	if c.isNodeSuspended(ctx, req.NodeID) {
		return false, "node is suspended", nil
	}

	return true, "", nil
}

// calculateReputationMultiplier calculates the multiplier based on reputation
func (c *Calculator) calculateReputationMultiplier(ctx context.Context, nodeID string) float64 {
	reputation := c.getNodeReputation(ctx, nodeID)

	if reputation < 40 {
		return c.config.ReputationMultipliers["0-39"]
	} else if reputation < 80 {
		return c.config.ReputationMultipliers["40-79"]
	}
	return c.config.ReputationMultipliers["80-100"]
}

// calculateStakeBonus calculates bonus based on staked amount
func (c *Calculator) calculateStakeBonus(ctx context.Context, nodeID string) float64 {
	stakedAmount := c.getNodeStakedAmount(ctx, nodeID)

	if stakedAmount < c.config.MinimumStake {
		return 0.0
	}

	// Up to 20% bonus for staking
	bonus := (float64(stakedAmount) / 1000.0 / float64(BaseUnitsPerAEV)) * 0.1
	if bonus > 0.2 {
		bonus = 0.2
	}

	return bonus
}

// getNodeReputation retrieves node reputation score
func (c *Calculator) getNodeReputation(ctx context.Context, nodeID string) float64 {
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"network_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return 50.0 // Default neutral reputation
	}

	return record.GetFloat("reputation_score")
}

// getNodeStakedAmount retrieves total staked amount for a node in base units
func (c *Calculator) getNodeStakedAmount(ctx context.Context, nodeID string) int64 {
	records, err := c.app.Dao().FindRecordsByFilter(
		"stakes",
		"node_id = {:nodeID} && unstaked_at = ''",
		"-created",
		100,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return 0
	}

	total := int64(0)
	for _, record := range records {
		total += MustRecordInt64(record, "amount")
	}

	return total
}

// isNodeSuspended checks if a node is suspended
func (c *Calculator) isNodeSuspended(ctx context.Context, nodeID string) bool {
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"network_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return true // Assume suspended if not found
	}

	status := record.GetString("status")
	return status == "suspended" || status == "quarantine"
}

// getLastReward retrieves the last reward of a specific type for a node
func (c *Calculator) getLastReward(ctx context.Context, nodeID string, rewardType RewardType) (*Reward, error) {
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && reward_type = {:type}",
		map[string]interface{}{
			"nodeID": nodeID,
			"type":   string(rewardType),
		},
	)

	if err != nil {
		return nil, err
	}

	return &Reward{
		ID:           record.GetString("reward_id"),
		NodeID:       record.GetString("node_id"),
		Type:         RewardType(record.GetString("reward_type")),
		Amount:       MustRecordInt64(record, "amount"),
		CalculatedAt: record.GetDateTime("calculated_at").Time(),
	}, nil
}

// generateRewardID generates a unique reward ID
func (c *Calculator) generateRewardID(req *RewardCalculationRequest) string {
	data := fmt.Sprintf("%s:%s:%d", req.NodeID, req.Type, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "reward_" + hex.EncodeToString(hash[:])[:16]
}

// StoreReward stores a calculated reward in the database
func (c *Calculator) StoreReward(ctx context.Context, reward *Reward) error {
	collection, err := c.app.Dao().FindCollectionByNameOrId("reward_distributions")
	if err != nil {
		return fmt.Errorf("collection not found: %w", err)
	}

	record := models.NewRecord(collection)

	record.Set("reward_id", reward.ID)
	record.Set("node_id", reward.NodeID)
	record.Set("reward_type", string(reward.Type))
	record.Set("amount", reward.Amount)
	record.Set("currency", reward.Currency)
	record.Set("base_amount", reward.BaseAmount)
	record.Set("bonus_amount", reward.BonusAmount)
	record.Set("multiplier", reward.Multiplier)
	record.Set("calculated_at", reward.CalculatedAt)

	distributedAt := ""
	if reward.DistributedAt != nil {
		distributedAt = reward.DistributedAt.Format(time.RFC3339)
	}
	record.Set("distributed_at", distributedAt)
	record.Set("transaction_id", reward.TransactionID)

	return c.app.Dao().SaveRecord(record)
}

// CalculateBatch calculates rewards for multiple nodes
func (c *Calculator) CalculateBatch(ctx context.Context, requests []*RewardCalculationRequest) ([]*RewardCalculationResponse, error) {
	responses := make([]*RewardCalculationResponse, len(requests))

	for i, req := range requests {
		resp, err := c.Calculate(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate reward %d: %w", i, err)
		}
		responses[i] = resp
	}

	return responses, nil
}
