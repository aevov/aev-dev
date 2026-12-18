package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
)

// 1700000009 creates the validator_keys collection: the validator set this
// node knows. Each row carries public material only — the validator id derived
// from the key, the x-only public key, the wallet address the key derives to,
// and the network registry node id the validator is registered under. The BIP-340
// secret never enters the database: validator secrets are 0600 keystore files
// under pb_data/validators, the same custody the node-held wallet uses. The
// rules are nil, so no REST surface reads or writes validator rows; the node
// reads them through the dao only.
func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)
		if _, err := dao.FindCollectionByNameOrId("validator_keys"); err == nil {
			return nil
		}
		collection := &models.Collection{
			Name:       "validator_keys",
			Type:       models.CollectionTypeBase,
			ListRule:   nil,
			ViewRule:   nil,
			CreateRule: nil,
			UpdateRule: nil,
			DeleteRule: nil,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "validator_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "public_key",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "wallet_address",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "node_id",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "created_at",
					Type:     schema.FieldTypeDate,
					Required: false,
				},
			),
			Indexes: []string{
				"CREATE INDEX idx_validator_wallet ON validator_keys (wallet_address)",
			},
		}
		return dao.SaveCollection(collection)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		collection, err := dao.FindCollectionByNameOrId("validator_keys")
		if err != nil {
			return err
		}
		return dao.DeleteCollection(collection)
	})
}
