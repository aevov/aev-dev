package migrations

import (
	"encoding/json"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
)

func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)

		// Create patterns collection
		patternsCollection := &models.Collection{
			Name:       "patterns",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "pattern_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
					Options: &schema.TextOptions{
						Min: intPtr(8),
						Max: intPtr(64),
					},
				},
				&schema.SchemaField{
					Name:     "category",
					Type:     schema.FieldTypeSelect,
					Required: true,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"nlp", "reasoning", "code", "creative", "factual", "custom"},
					},
				},
				&schema.SchemaField{
					Name:     "subcategory",
					Type:     schema.FieldTypeText,
					Required: false,
					Options: &schema.TextOptions{
						Max: intPtr(100),
					},
				},
				&schema.SchemaField{
					Name:     "pattern_data",
					Type:     schema.FieldTypeJson,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "keywords",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "embedding",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "confidence",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
						Max: floatPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "compressed_data",
					Type:     schema.FieldTypeFile,
					Required: false,
					Options: &schema.FileOptions{
						MaxSelect: 1,
						MaxSize:   52428800, // 50MB
					},
				},
				&schema.SchemaField{
					Name:     "source_model",
					Type:     schema.FieldTypeText,
					Required: false,
					Options: &schema.TextOptions{
						Max: intPtr(100),
					},
				},
				&schema.SchemaField{
					Name:     "quality_score",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
						Max: floatPtr(100),
					},
				},
				&schema.SchemaField{
					Name:     "usage_count",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
					},
				},
				&schema.SchemaField{
					Name:     "synced",
					Type:     schema.FieldTypeBool,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"active", "archived", "processing", "failed"},
					},
				},
			),
		}

		if err := dao.SaveCollection(patternsCollection); err != nil {
			return err
		}

		// Create aev_models collection
		aevModelsCollection := &models.Collection{
			Name:       "aev_models",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "model_name",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
					Options: &schema.TextOptions{
						Min: intPtr(3),
						Max: intPtr(100),
					},
				},
				&schema.SchemaField{
					Name:     "version",
					Type:     schema.FieldTypeText,
					Required: true,
					Options: &schema.TextOptions{
						Pattern: `^\d+\.\d+\.\d+$`,
					},
				},
				&schema.SchemaField{
					Name:     "description",
					Type:     schema.FieldTypeText,
					Required: false,
					Options: &schema.TextOptions{
						Max: intPtr(500),
					},
				},
				&schema.SchemaField{
					Name:     "model_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"conversational", "reasoning", "code", "specialized"},
					},
				},
				&schema.SchemaField{
					Name:     "model_data",
					Type:     schema.FieldTypeJson,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "model_file",
					Type:     schema.FieldTypeFile,
					Required: false,
					Options: &schema.FileOptions{
						MaxSelect: 1,
						MaxSize:   524288000, // 500MB
					},
				},
				&schema.SchemaField{
					Name:     "pattern_refs",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  patternsCollection.Id,
						CascadeDelete: false,
						MaxSelect:     nil,
					},
				},
				&schema.SchemaField{
					Name:     "compressed_size",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "original_size",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "compression_ratio",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "performance_metrics",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "download_count",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "rating",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
						Max: floatPtr(5),
					},
				},
				&schema.SchemaField{
					Name:     "is_public",
					Type:     schema.FieldTypeBool,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "price_aev",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "creator",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  "_users",
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
			),
		}

		if err := dao.SaveCollection(aevModelsCollection); err != nil {
			return err
		}

		// Create neurosymbolic_nodes collection
		nodesCollection := &models.Collection{
			Name:       "neurosymbolic_nodes",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "node_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "node_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"validator", "storage", "inference", "coordinator", "hybrid"},
					},
				},
				&schema.SchemaField{
					Name:     "public_key",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "endpoint",
					Type:     schema.FieldTypeUrl,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "capabilities",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "metadata",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "reputation_score",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
						Max: floatPtr(100),
					},
				},
				&schema.SchemaField{
					Name:     "total_validations",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "successful_validations",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "rewards_earned",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"online", "offline", "suspended", "maintenance"},
					},
				},
				&schema.SchemaField{
					Name:     "last_heartbeat",
					Type:     schema.FieldTypeDate,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "owner",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  "_users",
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
			),
		}

		if err := dao.SaveCollection(nodesCollection); err != nil {
			return err
		}

		// Create consensus_validations collection
		consensusCollection := &models.Collection{
			Name:       "consensus_validations",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "validation_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "pattern_ref",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  patternsCollection.Id,
						CascadeDelete: true,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "validator_node",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  nodesCollection.Id,
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "validation_result",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"approved", "rejected", "pending", "disputed"},
					},
				},
				&schema.SchemaField{
					Name:     "confidence",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(0),
						Max: floatPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "validation_data",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "consensus_round",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "signature",
					Type:     schema.FieldTypeText,
					Required: false,
				},
			),
		}

		if err := dao.SaveCollection(consensusCollection); err != nil {
			return err
		}

		// Create waterchain_transactions collection
		transactionsCollection := &models.Collection{
			Name:       "waterchain_transactions",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "tx_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "tx_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"reward", "payment", "stake", "transfer", "burn"},
					},
				},
				&schema.SchemaField{
					Name:     "from_node",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  nodesCollection.Id,
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "to_node",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  nodesCollection.Id,
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "amount",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "currency",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"pending", "confirmed", "failed", "cancelled"},
					},
				},
				&schema.SchemaField{
					Name:     "block_number",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "metadata",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "signature",
					Type:     schema.FieldTypeText,
					Required: false,
				},
			),
		}

		if err := dao.SaveCollection(transactionsCollection); err != nil {
			return err
		}

		return nil
	}, func(db dbx.Builder) error {
		dao := daos.New(db)

		// Delete collections in reverse order
		collections := []string{
			"waterchain_transactions",
			"consensus_validations",
			"neurosymbolic_nodes",
			"aev_models",
			"patterns",
		}

		for _, name := range collections {
			collection, err := dao.FindCollectionByNameOrId(name)
			if err != nil {
				continue
			}
			if err := dao.DeleteCollection(collection); err != nil {
				return err
			}
		}

		return nil
	})
}

func intPtr(i int) *int {
	return &i
}

func floatPtr(f float64) *float64 {
	return &f
}
