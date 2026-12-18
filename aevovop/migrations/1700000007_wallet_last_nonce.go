package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models/schema"
)

// 1700000007 adds the last_nonce text field to the wallets collection. It
// records the highest wallet-transfer nonce accepted for each wallet so a
// replayed request cannot reuse one. Text, not number: a nonce is a
// nanosecond-scale value that a float64 column would round, and a rounded
// nonce either refuses a legitimate transfer or accepts a replay.
func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("wallets")
		if err != nil {
			return err
		}
		if collection.Schema.GetFieldByName("last_nonce") == nil {
			collection.Schema.AddField(&schema.SchemaField{
				Name:     "last_nonce",
				Type:     schema.FieldTypeText,
				Required: false,
			})
		}
		return dao.SaveCollection(collection)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("wallets")
		if err != nil {
			return err
		}
		if field := collection.Schema.GetFieldByName("last_nonce"); field != nil {
			collection.Schema.RemoveField(field.Id)
		}
		return dao.SaveCollection(collection)
	})
}
