package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models/schema"
)

// 1700000006 adds the signature and public_key text fields to the
// transactions collection. Databases created after 1700000003 already carry
// both fields; this migration upgrades databases created before it.
func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("transactions")
		if err != nil {
			return err
		}
		for _, name := range []string{"signature", "public_key"} {
			if collection.Schema.GetFieldByName(name) == nil {
				collection.Schema.AddField(&schema.SchemaField{
					Name:     name,
					Type:     schema.FieldTypeText,
					Required: false,
				})
			}
		}
		return dao.SaveCollection(collection)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("transactions")
		if err != nil {
			return err
		}
		for _, name := range []string{"signature", "public_key"} {
			if field := collection.Schema.GetFieldByName(name); field != nil {
				collection.Schema.RemoveField(field.Id)
			}
		}
		return dao.SaveCollection(collection)
	})
}
