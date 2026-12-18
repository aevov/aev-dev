package migrations

import (
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models/schema"
)

// rewardDistributionColumns names the nine columns the reward runtime writes and
// 1700000001 never declared. A key that is not in the collection schema is
// dropped by ColumnValueMap on save, so a write to one of these names before
// this migration runs stores nothing and reads back empty.
var rewardDistributionColumns = []struct {
	Name     string
	Type     string
	Required bool
}{
	{Name: "node_id", Type: schema.FieldTypeText},
	{Name: "amount", Type: schema.FieldTypeNumber},
	{Name: "base_amount", Type: schema.FieldTypeNumber},
	{Name: "bonus_amount", Type: schema.FieldTypeNumber},
	{Name: "multiplier", Type: schema.FieldTypeNumber},
	{Name: "currency", Type: schema.FieldTypeText},
	{Name: "calculated_at", Type: schema.FieldTypeDate},
	{Name: "distributed_at", Type: schema.FieldTypeDate},
	{Name: "transaction_id", Type: schema.FieldTypeText},
}

// rewardDistributionTypesHeldBySchema is the reward_type value list 1700000001
// published. Down restores exactly this list.
var rewardDistributionTypesHeldBySchema = []string{
	"pattern_contribution",
	"model_improvement",
	"validation",
	"storage_provision",
	"inference_execution",
	"network_participation",
}

// rewardDistributionTypesAddedByRuntime are the reward_type values the runtime
// writes that the published list does not hold. validation, storage_provision
// and inference_execution appear in both and are not repeated.
var rewardDistributionTypesAddedByRuntime = []string{
	"pattern_submission",
	"uptime",
	"referral",
	"bonus",
	"penalty",
}

// 1700000010 adds the base-unit columns to reward_distributions and widens its
// reward_type list.
//
// The collection 1700000001 published carries distribution_id, reward_type,
// recipient_node, amount_aev, related_entity_type, related_entity_id, status
// and metadata. The reward runtime writes node_id, amount, base_amount,
// bonus_amount, multiplier, currency, calculated_at, distributed_at and
// transaction_id, and keys rows on distribution_id rather than the reward_id it
// generates. Every one of those nine names is absent from the schema, so
// SaveRecord drops them: the row lands with distribution_id empty and
// amount_aev at its numeric default of 0, and a read of any of the nine fails
// because the filter resolver refuses a field the collection does not have.
//
// The change is additive. amount_aev and recipient_node stay in the published
// schema because a published surface may read them, and dropping a relation
// column can fail while an index still references it, which would stop the
// deploy. No existing row is converted: rows written before this migration
// hold no base-unit value under any name, so converting them would mean
// inventing an amount that was never stored.
//
// The reward_type list becomes the union of both vocabularies. The runtime
// writes pattern_submission, uptime, referral, bonus and penalty, and a select
// field that does not list the value it is given is a schema the runtime and
// the published surface disagree about.
func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("reward_distributions")
		if err != nil {
			return err
		}

		for _, column := range rewardDistributionColumns {
			if collection.Schema.GetFieldByName(column.Name) != nil {
				continue
			}
			collection.Schema.AddField(&schema.SchemaField{
				Name:     column.Name,
				Type:     column.Type,
				Required: column.Required,
			})
		}

		if field := collection.Schema.GetFieldByName("reward_type"); field != nil {
			options, ok := field.Options.(*schema.SelectOptions)
			if !ok {
				return fmt.Errorf("reward_type holds options of type %T, want *schema.SelectOptions", field.Options)
			}
			values := append([]string{}, rewardDistributionTypesHeldBySchema...)
			values = append(values, rewardDistributionTypesAddedByRuntime...)
			field.Options = &schema.SelectOptions{MaxSelect: options.MaxSelect, Values: values}
		}

		return dao.SaveCollection(collection)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("reward_distributions")
		if err != nil {
			return err
		}

		for _, column := range rewardDistributionColumns {
			if field := collection.Schema.GetFieldByName(column.Name); field != nil {
				collection.Schema.RemoveField(field.Id)
			}
		}

		if field := collection.Schema.GetFieldByName("reward_type"); field != nil {
			options, ok := field.Options.(*schema.SelectOptions)
			if !ok {
				return fmt.Errorf("reward_type holds options of type %T, want *schema.SelectOptions", field.Options)
			}
			field.Options = &schema.SelectOptions{MaxSelect: options.MaxSelect, Values: append([]string{}, rewardDistributionTypesHeldBySchema...)}
		}

		return dao.SaveCollection(collection)
	})
}
