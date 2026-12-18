package rewards

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase/models"
)

// dbTime renders a timestamp for a PocketBase date column. The column stores
// text, and every read of one of these columns either orders on the stored
// string or ranges over it, so the stored value and the comparison value must
// carry the same layout and the same offset. UTC gives every value a fixed "Z"
// suffix; a local offset would let a value stored under one offset sort against
// a comparison string carrying another.
func dbTime(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}

// recordToReward reads one reward_distributions row. The columns it reads are
// the nine 1700000010 added plus distribution_id, reward_type and status, which
// 1700000001 published. amount_aev is not read: the runtime writes base units
// into amount and never writes the AEV column, so a row carries 0 there.
func recordToReward(record *models.Record) (*Reward, error) {
	distributionID := record.GetString("distribution_id")

	amount, err := RecordInt64(record, "amount")
	if err != nil {
		return nil, fmt.Errorf("reward %s amount: %w", distributionID, err)
	}
	baseAmount, err := RecordInt64(record, "base_amount")
	if err != nil {
		return nil, fmt.Errorf("reward %s base_amount: %w", distributionID, err)
	}
	bonusAmount, err := RecordInt64(record, "bonus_amount")
	if err != nil {
		return nil, fmt.Errorf("reward %s bonus_amount: %w", distributionID, err)
	}

	return &Reward{
		ID:            distributionID,
		NodeID:        record.GetString("node_id"),
		Type:          RewardType(record.GetString("reward_type")),
		Amount:        amount,
		Currency:      record.GetString("currency"),
		BaseAmount:    baseAmount,
		BonusAmount:   bonusAmount,
		Multiplier:    record.GetFloat("multiplier"),
		CalculatedAt:  record.GetDateTime("calculated_at").Time(),
		TransactionID: record.GetString("transaction_id"),
	}, nil
}

// rewardMetadataJSON encodes the rates the calculation applied, plus whatever the
// request carried, into the metadata column. A Go map handed to record.Set does
// not bind to the column, so the value is marshalled here as the transaction
// manager marshals its own metadata.
func rewardMetadataJSON(reward *Reward) (string, error) {
	metadata := make(map[string]interface{}, len(reward.Factors)+len(reward.Metadata))
	for name, value := range reward.Factors {
		metadata[name] = value
	}
	for name, value := range reward.Metadata {
		metadata[name] = value
	}

	encoded, err := json.Marshal(metadata)
	if err != nil {
		return "", fmt.Errorf("encoding reward metadata: %w", err)
	}
	return string(encoded), nil
}
