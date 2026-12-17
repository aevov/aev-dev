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
		// Wallets Collection
		// ============================================================
		walletsCollection := &models.Collection{
			Name:   "wallets",
			Type:   models.CollectionTypeBase,
			System: false,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "wallet_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "address",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "node_id",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "balance",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "locked_balance",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "staked_balance",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "currency",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "public_key",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "last_activity_at",
					Type:     schema.FieldTypeDate,
					Required: true,
				},
			),
			Indexes: []string{
				"CREATE INDEX idx_wallet_address ON wallets (address)",
				"CREATE INDEX idx_wallet_node ON wallets (node_id)",
			},
		}

		if err := dao.SaveCollection(walletsCollection); err != nil {
			return err
		}

		// ============================================================
		// Transactions Collection
		// ============================================================
		transactionsCollection := &models.Collection{
			Name:   "transactions",
			Type:   models.CollectionTypeBase,
			System: false,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "transaction_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "type",
					Type:     schema.FieldTypeSelect,
					Required: true,
					Options: &schema.SelectOptions{
						Values: []string{
							"reward",
							"transfer",
							"stake",
							"unstake",
							"penalty",
							"bonus",
						},
					},
				},
				&schema.SchemaField{
					Name:     "from",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "to",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "amount",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "currency",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeSelect,
					Required: true,
					Options: &schema.SelectOptions{
						Values: []string{
							"pending",
							"confirmed",
							"failed",
							"cancelled",
						},
					},
				},
				&schema.SchemaField{
					Name:     "hash",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "block_height",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "fee",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "metadata",
					Type:     schema.FieldTypeJson,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "confirmed_at",
					Type:     schema.FieldTypeDate,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "fail_reason",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "signature",
					Type:     schema.FieldTypeText,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "public_key",
					Type:     schema.FieldTypeText,
					Required: false,
				},
			),
			Indexes: []string{
				"CREATE INDEX idx_transaction_hash ON transactions (hash)",
				"CREATE INDEX idx_transaction_from ON transactions (\"from\")",
				"CREATE INDEX idx_transaction_to ON transactions (\"to\")",
				"CREATE INDEX idx_transaction_status ON transactions (status)",
			},
		}

		if err := dao.SaveCollection(transactionsCollection); err != nil {
			return err
		}

		// ============================================================
		// Stakes Collection
		// ============================================================
		stakesCollection := &models.Collection{
			Name:   "stakes",
			Type:   models.CollectionTypeBase,
			System: false,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "stake_id",
					Type:     schema.FieldTypeText,
					Required: true,
					Unique:   true,
				},
				&schema.SchemaField{
					Name:     "node_id",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "wallet_address",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "amount",
					Type:     schema.FieldTypeNumber,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "currency",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "locked_until",
					Type:     schema.FieldTypeDate,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "started_at",
					Type:     schema.FieldTypeDate,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "unstaked_at",
					Type:     schema.FieldTypeDate,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "slashed",
					Type:     schema.FieldTypeBool,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "slash_amount",
					Type:     schema.FieldTypeNumber,
					Required: false,
				},
				&schema.SchemaField{
					Name:     "slash_reason",
					Type:     schema.FieldTypeText,
					Required: false,
				},
			),
			Indexes: []string{
				"CREATE INDEX idx_stake_node ON stakes (node_id)",
				"CREATE INDEX idx_stake_wallet ON stakes (wallet_address)",
				"CREATE INDEX idx_stake_status ON stakes (unstaked_at, slashed)",
			},
		}

		if err := dao.SaveCollection(stakesCollection); err != nil {
			return err
		}

		return nil
	}, func(db dbx.Builder) error {
		dao := daos.New(db)

		// Drop collections in reverse order
		collections := []string{"stakes", "transactions", "wallets"}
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
