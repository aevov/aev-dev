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
	// The registry row is read once and carries both readings the calculation
	// needs: the reputation the multiplier bands select and the status that
	// admits the node. A node with no row is a refusal that names the missing
	// row, not a node invented at a default reputation.
	row, err := c.registryRow(ctx, req.NodeID)
	if err != nil {
		return &RewardCalculationResponse{Eligible: false, Reason: err.Error()}, nil
	}

	// Check eligibility
	if eligible, reason, nextEligible := c.checkEligibility(ctx, req, row); !eligible {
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
	reputationMultiplier := c.calculateReputationMultiplier(row.GetFloat("reputation_score"))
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
	stakeBonus, err := c.calculateStakeBonus(ctx, req.NodeID)
	if err != nil {
		return nil, err
	}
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

// registryRow reads the network registry row for a node. The collection is
// neurosymbolic_nodes, published by 1700000000; no migration ever created
// network_nodes, so a read of that name fails in the filter resolver before any
// SQL runs and every calculation came back refused with a reason that named a
// collection the database does not hold.
func (c *Calculator) registryRow(ctx context.Context, nodeID string) (*models.Record, error) {
	record, err := c.app.Dao().FindFirstRecordByFilter(
		"neurosymbolic_nodes",
		"node_id = {:nodeID}",
		map[string]interface{}{"nodeID": nodeID},
	)
	if err != nil {
		return nil, fmt.Errorf("no network registry node %s: %w", nodeID, err)
	}
	return record, nil
}

// checkEligibility applies the three refusals a calculation must survive: the
// registry's minimum reputation, the registry's online status, and the cooldown
// the configuration names for this reward type. It takes the row Calculate
// already read so the registry is read once per calculation.
func (c *Calculator) checkEligibility(ctx context.Context, req *RewardCalculationRequest, row *models.Record) (bool, string, *time.Time) {
	// Check minimum reputation
	reputation := row.GetFloat("reputation_score")
	if reputation < c.config.MinimumReputation {
		return false, fmt.Sprintf("reputation too low: %.1f (minimum: %.1f)", reputation, c.config.MinimumReputation), nil
	}

	// Check node status. The registry holds online, offline, suspended and
	// maintenance; only online earns, and the refusal names both the status the
	// row holds and the status the rule wants so a refusal that covers every
	// node cannot read as a refusal that names one.
	status := row.GetString("status")
	if status != "online" {
		return false, fmt.Sprintf("network registry status is %q, want %q", status, "online"), nil
	}

	// Check cooldown
	cooldown, exists := c.config.RewardCooldowns[req.Type]
	if exists && cooldown > 0 {
		lastReward, err := c.getLastReward(ctx, req.NodeID, req.Type)
		if err == nil && lastReward != nil && !lastReward.CalculatedAt.IsZero() {
			nextEligible := lastReward.CalculatedAt.Add(time.Duration(cooldown) * time.Second)
			if time.Now().Before(nextEligible) {
				return false, fmt.Sprintf("cooldown period active until %s", dbTime(nextEligible)), &nextEligible
			}
		}
	}

	return true, "", nil
}

// calculateReputationMultiplier calculates the multiplier based on reputation
func (c *Calculator) calculateReputationMultiplier(reputation float64) float64 {
	if reputation < 40 {
		return c.config.ReputationMultipliers["0-39"]
	} else if reputation < 80 {
		return c.config.ReputationMultipliers["40-79"]
	}
	return c.config.ReputationMultipliers["80-100"]
}

// calculateStakeBonus calculates bonus based on staked amount
func (c *Calculator) calculateStakeBonus(ctx context.Context, nodeID string) (float64, error) {
	stakedAmount, err := c.getNodeStakedAmount(ctx, nodeID)
	if err != nil {
		return 0, err
	}

	if stakedAmount < c.config.MinimumStake {
		return 0.0, nil
	}

	// Up to 20% bonus for staking
	bonus := (float64(stakedAmount) / 1000.0 / float64(BaseUnitsPerAEV)) * 0.1
	if bonus > 0.2 {
		bonus = 0.2
	}

	return bonus, nil
}

// getNodeStakedAmount retrieves total staked amount for a node in base units.
// A stake that was slashed keeps no unstaked_at, because slashing reduces the
// amount and records the penalty without closing the position: the status field
// the stake carries is the only reading that excludes it, so a bonus computed
// from the unstaked filter alone would pay a rate on an amount that was taken.
func (c *Calculator) getNodeStakedAmount(ctx context.Context, nodeID string) (int64, error) {
	records, err := c.app.Dao().FindRecordsByFilter(
		"stakes",
		"node_id = {:nodeID} && unstaked_at = '' && slashed = false",
		"-created",
		100,
		0,
		map[string]interface{}{"nodeID": nodeID},
	)

	if err != nil {
		return 0, fmt.Errorf("failed to read stakes for %s: %w", nodeID, err)
	}

	total := int64(0)
	for _, record := range records {
		amount, err := RecordInt64(record, "amount")
		if err != nil {
			return 0, fmt.Errorf("stake %s: %w", record.GetString("stake_id"), err)
		}
		total += amount
	}

	return total, nil
}

// getLastReward retrieves the most recent reward of a specific type for a node.
// The sort is what makes "most recent" a reading: without it the row the read
// returns is whichever the database hands back first, and a cooldown measured
// against an older row allows a reward inside the window the newer row opened.
func (c *Calculator) getLastReward(ctx context.Context, nodeID string, rewardType RewardType) (*Reward, error) {
	records, err := c.app.Dao().FindRecordsByFilter(
		"reward_distributions",
		"node_id = {:nodeID} && reward_type = {:type}",
		"-calculated_at",
		1,
		0,
		map[string]interface{}{
			"nodeID": nodeID,
			"type":   string(rewardType),
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to read rewards for %s: %w", nodeID, err)
	}

	if len(records) == 0 {
		return nil, nil
	}

	return recordToReward(records[0])
}

// generateRewardID generates a unique reward ID
func (c *Calculator) generateRewardID(req *RewardCalculationRequest) string {
	data := fmt.Sprintf("%s:%s:%d", req.NodeID, req.Type, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "reward_" + hex.EncodeToString(hash[:])[:16]
}

// StoreReward stores a calculated reward in the database.
//
// The row is keyed on distribution_id, the column 1700000001 published and the
// column every later read filters on, because the id the caller holds is this
// id. reward_id is not a column of the collection: a key outside the schema is
// dropped when the record is saved, so writing it stored nothing and left the
// row unfindable by the id the response carried.
//
// The row enters the collection as pending, which is the state the distributor's
// pending reads select on, and the rates the calculation applied go into
// metadata so a stored row carries the factors that produced its amount.
func (c *Calculator) StoreReward(ctx context.Context, reward *Reward) error {
	collection, err := c.app.Dao().FindCollectionByNameOrId("reward_distributions")
	if err != nil {
		return fmt.Errorf("collection not found: %w", err)
	}

	metadata, err := rewardMetadataJSON(reward)
	if err != nil {
		return err
	}

	record := models.NewRecord(collection)

	record.Set("distribution_id", reward.ID)
	record.Set("node_id", reward.NodeID)
	record.Set("reward_type", string(reward.Type))
	record.Set("amount", reward.Amount)
	record.Set("currency", reward.Currency)
	record.Set("base_amount", reward.BaseAmount)
	record.Set("bonus_amount", reward.BonusAmount)
	record.Set("multiplier", reward.Multiplier)
	record.Set("calculated_at", dbTime(reward.CalculatedAt))
	record.Set("distributed_at", "")
	record.Set("transaction_id", "")
	record.Set("status", "pending")
	record.Set("metadata", metadata)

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
