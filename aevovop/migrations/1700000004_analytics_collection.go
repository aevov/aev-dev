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

		// ============================================================
		// System Analytics Collection
		// ============================================================
		analyticsCollection := &models.Collection{
			Name:   "system_analytics",
			Type:   models.CollectionTypeBase,
			System: false,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "metric_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "name",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "type",
					Type:     schema.FieldTypeSelect,
					Required: true,
					Options: &schema.SelectOptions{
						Values: []string{
							"counter",
							"gauge",
							"histogram",
							"summary",
						},
					},
				},
				&schema.SchemaField{
					Name:     "category",
					Type:     schema.FieldTypeSelect,
					Required: true,
					Options: &schema.SelectOptions{
						Values: []string{
							"system",
							"node",
							"consensus",
							"storage",
							"reward",
							"network",
							"inference",
							"pattern",
						},
					},
				},
				&schema.SchemaField{
					Name:     "value",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "unit",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "labels",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "metadata",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "timestamp",
					Type:     schema.FieldTypeDate,
					Required: true,
				},
			),
			Indexes: []string{
				"CREATE INDEX idx_analytics_name ON system_analytics (name)",
				"CREATE INDEX idx_analytics_category ON system_analytics (category)",
				"CREATE INDEX idx_analytics_timestamp ON system_analytics (timestamp)",
				"CREATE INDEX idx_analytics_name_timestamp ON system_analytics (name, timestamp)",
			},
		}

		// A fresh database reaches this migration with system_analytics
		// already created by 1700000001 under a different schema. Adopt the
		// existing collection's id so SaveCollection updates it in place
		// instead of inserting a second row with the same unique name.
		// A fresh database reaches this migration with system_analytics
		// already created by 1700000001 under a different schema. Update the
		// loaded collection in place instead of inserting a second row with
		// the same unique name (the pattern migrations 1700000006 uses).
		if existing, findErr := dao.FindCollectionByNameOrId("system_analytics"); findErr == nil {
			existing.Schema = analyticsCollection.Schema
			existing.Indexes = analyticsCollection.Indexes
			return dao.SaveCollection(existing)
		}

		if err := dao.SaveCollection(analyticsCollection); err != nil {
			return err
		}

		return nil
	}, func(db dbx.Builder) error {
		dao := daos.New(db)

		// Drop collection
		collection, err := dao.FindCollectionByNameOrId("system_analytics")
		if err != nil {
			return err
		}

		return dao.DeleteCollection(collection)
	})
}
