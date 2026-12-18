package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
)

// 1700000008 creates the chain_blocks collection, the persistence store for
// the WaterChain. Each row carries one canonical block: the full block as
// JSON in "block" plus "height" and "hash" as indexed columns, both unique,
// so a duplicate height or hash is refused by the database itself. The rules
// are nil: no REST access to block rows, the node reads and writes them
// through the dao only. The collection lives in the same SQLite database as
// the wallet ledger, which the deployment volume already persists.
func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)
		if _, err := dao.FindCollectionByNameOrId("chain_blocks"); err == nil {
			return nil
		}
		collection := &models.Collection{
			Name:       "chain_blocks",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "height",
					Type:     schema.FieldTypeNumber,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "hash",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "block",
					Type:     schema.FieldTypeJson,
					Required: true,
				},
			),
		}
		return dao.SaveCollection(collection)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("chain_blocks")
		if err != nil {
			return err
		}
		return dao.DeleteCollection(collection)
	})
}
