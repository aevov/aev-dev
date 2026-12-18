package rewards

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/models"
)

// BaseUnitsPerAEV is the fixed width of the designated record: balances are
// fixed-width integers of base units at 6 decimals, never floats.
const BaseUnitsPerAEV int64 = 1000000

// ScaleRound converts a base-unit amount by a rate and rounds the product to
// the nearest base unit. Rates (percentages, multipliers) stay floats; the
// stored result is always an integer count of base units.
func ScaleRound(amount int64, rate float64) int64 {
	return int64(math.Round(float64(amount) * rate))
}

// FromAEV converts an AEV amount expressed as a float to base units. Used for
// configuration values and for converting legacy database rows.
func FromAEV(aev float64) int64 {
	return int64(math.Round(aev * float64(BaseUnitsPerAEV)))
}

// ToAEVString renders base units as a decimal string with exactly 6 fraction
// digits, so an error message or log line never implies a rounded balance.
func ToAEVString(base int64) string {
	neg := base < 0
	if neg {
		base = -base
	}
	intPart := base / BaseUnitsPerAEV
	fracPart := base % BaseUnitsPerAEV
	s := strconv.FormatInt(intPart, 10) + "."
	frac := strconv.FormatInt(fracPart, 10)
	for len(frac) < 6 {
		frac = "0" + frac
	}
	if neg {
		s = "-" + s
	}
	return s + frac
}

// ParseAmount parses a decimal AEV string with at most 6 fraction digits into
// base units. It refuses fractions finer than the designated width and any
// negative or non-numeric input.
func ParseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}
	if s[0] == '-' {
		return 0, fmt.Errorf("amount must not be negative: %q", s)
	}
	intPart, fracPart, hasFrac := strings.Cut(s, ".")
	if hasFrac && len(fracPart) > 6 {
		return 0, fmt.Errorf("amount %q has more than 6 decimal places", s)
	}
	if len(fracPart) < 6 {
		fracPart += strings.Repeat("0", 6-len(fracPart))
	}
	intVal, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}
	fracVal, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}
	return intVal*BaseUnitsPerAEV + fracVal, nil
}

// RecordInt64 reads a base-unit field from a PocketBase record. The columns
// hold integer values; SQLite may hand them back as int64 or as a
// float64 holding an exact integer, and both cases convert without loss
// because base-unit counts stay far below 2^53.
func RecordInt64(record *models.Record, field string) (int64, error) {
	switch v := record.Get(field).(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		if v != math.Trunc(v) {
			return 0, fmt.Errorf("field %q holds a fractional value: %v", field, v)
		}
		return int64(v), nil
	case nil:
		return 0, nil
	default:
		return 0, fmt.Errorf("field %q holds unexpected type %T", field, v)
	}
}

// MustRecordInt64 reads a base-unit field and panics on a malformed row.
// It is for paths where a fractional stored value is a data defect the
// caller cannot recover from, not for user input.
func MustRecordInt64(record *models.Record, field string) int64 {
	v, err := RecordInt64(record, field)
	if err != nil {
		panic(err)
	}
	return v
}

// amountColumns lists every amount-bearing column the base-unit migration
// converts, keyed by table.
var amountColumns = map[string][]string{
	"wallets":              {"balance", "locked_balance", "staked_balance"},
	"transactions":         {"amount", "fee"},
	"stakes":               {"amount", "slash_amount"},
	"reward_distributions": {"amount", "base_amount", "bonus_amount"},
}

// columnExists reports whether a SQLite table carries a column. The
// converters skip columns that are absent: the migration list names columns
// by their intended schema, and databases whose collections drifted (for
// example reward_distributions built with amount_aev) must still migrate
// instead of failing on "no such column".
func columnExists(db dbx.Builder, table, column string) (bool, error) {
	var row struct {
		Name string
	}
	err := db.NewQuery("SELECT name FROM pragma_table_info({:table}) WHERE name = {:column}").
		Bind(dbx.Params{"table": table, "column": column}).
		One(&row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ConvertAmountsToBaseUnits multiplies every amount column by
// BaseUnitsPerAEV and rounds to the nearest integer, in place. Rows written
// after this migration hold base units already; multiplying zero rows is a
// no-op, so the migration is safe on a database created after it as well.
func ConvertAmountsToBaseUnits(db dbx.Builder) error {
	for table, columns := range amountColumns {
		sets := make([]string, 0, len(columns))
		for _, col := range columns {
			ok, err := columnExists(db, table, col)
			if err != nil {
				return fmt.Errorf("checking %s.%s: %w", table, col, err)
			}
			if !ok {
				continue
			}
			sets = append(sets, fmt.Sprintf("%s = CAST(ROUND(%s * %d) AS INTEGER)", col, col, BaseUnitsPerAEV))
		}
		if len(sets) == 0 {
			continue
		}
		stmt := fmt.Sprintf("UPDATE %s SET %s", table, strings.Join(sets, ", "))
		if _, err := db.NewQuery(stmt).Execute(); err != nil {
			return fmt.Errorf("converting %s: %w", table, err)
		}
	}
	return nil
}

// ConvertAmountsToAEV is the reverse of ConvertAmountsToBaseUnits. It
// divides by BaseUnitsPerAEV and rounds, so a database converted back loses
// sub-base-unit precision; it exists only for rollback of the migration.
func ConvertAmountsToAEV(db dbx.Builder) error {
	for table, columns := range amountColumns {
		sets := make([]string, 0, len(columns))
		for _, col := range columns {
			ok, err := columnExists(db, table, col)
			if err != nil {
				return fmt.Errorf("checking %s.%s: %w", table, col, err)
			}
			if !ok {
				continue
			}
			sets = append(sets, fmt.Sprintf("%s = ROUND(%s / %d.0)", col, col, BaseUnitsPerAEV))
		}
		if len(sets) == 0 {
			continue
		}
		stmt := fmt.Sprintf("UPDATE %s SET %s", table, strings.Join(sets, ", "))
		if _, err := db.NewQuery(stmt).Execute(); err != nil {
			return fmt.Errorf("converting %s: %w", table, err)
		}
	}
	return nil
}
