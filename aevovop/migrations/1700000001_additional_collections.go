package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
)

func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)

		// Get references to existing collections
		patternsCollection, _ := dao.FindCollectionByNameOrId("patterns")
		aevModelsCollection, _ := dao.FindCollectionByNameOrId("aev_models")
		nodesCollection, _ := dao.FindCollectionByNameOrId("neurosymbolic_nodes")

		// Create storage_chunks collection
		storageChunksCollection := &models.Collection{
			Name:       "storage_chunks",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "chunk_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "chunk_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"pattern", "model", "embedding", "cache", "user_data"},
					},
				},
				&schema.SchemaField{
					Name:     "storage_locations",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "chunk_file",
					Type:     schema.FieldTypeFile,
					Required: false,
					Options: &schema.FileOptions{
						MaxSelect: 1,
						MaxSize:   104857600, // 100MB
					},
				},
				&schema.SchemaField{
					Name:     "content_hash",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "size_bytes",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "compression",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"none", "gzip", "brotli", "zstd"},
					},
				},
				&schema.SchemaField{
					Name:     "encryption",
					Type:     schema.FieldTypeBool,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "redundancy_factor",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "access_count",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "last_accessed",
					Type:     schema.FieldTypeDate,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"active", "syncing", "archived", "corrupted"},
					},
				},
			),
		}

		if err := dao.SaveCollection(storageChunksCollection); err != nil {
			return err
		}

		// Create inference_sessions collection
		inferenceSessionsCollection := &models.Collection{
			Name:       "inference_sessions",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "session_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "user",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  "_users",
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "model_ref",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  aevModelsCollection.Id,
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "query",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "response",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "context",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "matched_patterns",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  patternsCollection.Id,
						CascadeDelete: false,
						MaxSelect:     nil,
					},
				},
				&schema.SchemaField{
					Name:     "confidence_score",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "execution_time_ms",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "reasoning_trace",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "feedback_rating",
					Type:     schema.FieldTypeNumber,
					Required: false,
					Options: &schema.NumberOptions{
						Min: floatPtr(1),
						Max: floatPtr(5),
					},
				},
			),
		}

		if err := dao.SaveCollection(inferenceSessionsCollection); err != nil {
			return err
		}

		// Create flow_templates collection
		flowTemplatesCollection := &models.Collection{
			Name:       "flow_templates",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "template_name",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "description",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "category",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"data_processing", "ai_workflow", "automation", "integration", "custom"},
					},
				},
				&schema.SchemaField{
					Name:     "flow_definition",
					Type:     schema.FieldTypeJson,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "thumbnail",
					Type:     schema.FieldTypeFile,
					Required: false,
					Options: &schema.FileOptions{
						MaxSelect: 1,
						MaxSize:   5242880, // 5MB
					},
				},
				&schema.SchemaField{
					Name:     "is_public",
					Type:     schema.FieldTypeBool,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "usage_count",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "rating",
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

		if err := dao.SaveCollection(flowTemplatesCollection); err != nil {
			return err
		}

		// Create reward_distributions collection
		rewardDistributionsCollection := &models.Collection{
			Name:       "reward_distributions",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "distribution_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "reward_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values: []string{
							"pattern_contribution",
							"model_improvement",
							"validation",
							"storage_provision",
							"inference_execution",
							"network_participation",
						},
					},
				},
				&schema.SchemaField{
					Name:     "recipient_node",
					Type:     schema.FieldTypeRelation,
					Required: false,
					Options: &schema.RelationOptions{
						CollectionId:  nodesCollection.Id,
						CascadeDelete: false,
						MaxSelect:     intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "amount_aev",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "related_entity_type",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "related_entity_id",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"pending", "distributed", "failed"},
					},
				},
				&schema.SchemaField{
					Name:     "metadata",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
			),
		}

		if err := dao.SaveCollection(rewardDistributionsCollection); err != nil {
			return err
		}

		// Create system_analytics collection
		systemAnalyticsCollection := &models.Collection{
			Name:       "system_analytics",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "metric_name",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "metric_type",
					Type:     schema.FieldTypeSelect,
					Required: false,
					Options: &schema.SelectOptions{
						MaxSelect: 1,
						Values:    []string{"counter", "gauge", "histogram", "summary"},
					},
				},
				&schema.SchemaField{
					Name:     "value",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "dimensions",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "timestamp",
					Type:     schema.FieldTypeDate,
					Required: true,
				},
			),
		}

		if err := dao.SaveCollection(systemAnalyticsCollection); err != nil {
			return err
		}

		return nil
	}, func(db dbx.Builder) error {
		dao := daos.New(db)

		// Delete collections in reverse order
		collections := []string{
			"system_analytics",
			"reward_distributions",
			"flow_templates",
			"inference_sessions",
			"storage_chunks",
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
