package migrations

import (
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/pocketbase/dbx"
	m "github.com/pocketbase/pocketbase/migrations"
)

// 1700000005 converts every amount column from AEV floats to fixed-width
// integer base units at 6 decimals, the width the designated record names.
// Rows written after this migration already hold base units; multiplying zero
// rows is a no-op, so a database created after the migration is unaffected.
func init() {
	m.Register(func(db dbx.Builder) error {
		return rewards.ConvertAmountsToBaseUnits(db)
	}, func(db dbx.Builder) error {
		return rewards.ConvertAmountsToAEV(db)
	})
}
