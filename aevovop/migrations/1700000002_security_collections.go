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

		// Create security_scans collection
		scansCollection := &models.Collection{}
		scansCollection.Name = "security_scans"
		scansCollection.Type = models.CollectionTypeBase
		scansCollection.Schema = schema.NewSchema()
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "scan_id",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "target",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "started_at",
			Type:     schema.FieldTypeDate,
			Required: true,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "completed_at",
			Type:     schema.FieldTypeDate,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "duration_ms",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "processes_scanned",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "threat_level",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "total_detections",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "critical_detections",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})
		scansCollection.Schema.AddField(&schema.SchemaField{
			Name:     "high_detections",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})

		if err := dao.SaveCollection(scansCollection); err != nil {
			return err
		}

		// Create security_detections collection
		detectionsCollection := &models.Collection{}
		detectionsCollection.Name = "security_detections"
		detectionsCollection.Type = models.CollectionTypeBase
		detectionsCollection.Schema = schema.NewSchema()
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "detection_id",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "type",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "level",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "process_id",
			Type:     schema.FieldTypeNumber,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "process_name",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "description",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "evidence",
			Type:     schema.FieldTypeJson,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "mitre_mapping",
			Type:     schema.FieldTypeJson,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "remediation",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "detected_at",
			Type:     schema.FieldTypeDate,
			Required: true,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "resolved",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "resolved_at",
			Type:     schema.FieldTypeDate,
			Required: false,
		})
		detectionsCollection.Schema.AddField(&schema.SchemaField{
			Name:     "auto_quarantined",
			Type:     schema.FieldTypeBool,
			Required: false,
		})

		if err := dao.SaveCollection(detectionsCollection); err != nil {
			return err
		}

		// Create security_quarantine collection
		quarantineCollection := &models.Collection{}
		quarantineCollection.Name = "security_quarantine"
		quarantineCollection.Type = models.CollectionTypeBase
		quarantineCollection.Schema = schema.NewSchema()
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "quarantine_id",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "detection_id",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "item_type",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "original_path",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "quarantined_path",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "hash",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "quarantined_at",
			Type:     schema.FieldTypeDate,
			Required: true,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "restored",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		quarantineCollection.Schema.AddField(&schema.SchemaField{
			Name:     "restored_at",
			Type:     schema.FieldTypeDate,
			Required: false,
		})

		if err := dao.SaveCollection(quarantineCollection); err != nil {
			return err
		}

		// Create security_policies collection
		policiesCollection := &models.Collection{}
		policiesCollection.Name = "security_policies"
		policiesCollection.Type = models.CollectionTypeBase
		policiesCollection.Schema = schema.NewSchema()
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "policy_id",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "name",
			Type:     schema.FieldTypeText,
			Required: true,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "enabled",
			Type:     schema.FieldTypeBool,
			Required: true,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "auto_quarantine",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "quarantine_threshold",
			Type:     schema.FieldTypeText,
			Required: false,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "block_executables",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "monitor_network_traffic",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "file_integrity_monitoring",
			Type:     schema.FieldTypeBool,
			Required: false,
		})
		policiesCollection.Schema.AddField(&schema.SchemaField{
			Name:     "watched_paths",
			Type:     schema.FieldTypeJson,
			Required: false,
		})

		if err := dao.SaveCollection(policiesCollection); err != nil {
			return err
		}

		return nil
	}, func(db dbx.Builder) error {
		dao := daos.New(db)

		// Drop collections in reverse order
		collections := []string{
			"security_policies",
			"security_quarantine",
			"security_detections",
			"security_scans",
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
