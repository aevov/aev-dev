package rewards

import (
	"testing"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"

	_ "modernc.org/sqlite"
)

func TestScaleRound(t *testing.T) {
	cases := []struct {
		name   string
		amount int64
		rate   float64
		want   int64
	}{
		{"half of ten AEV", 10_000_000, 0.5, 5_000_000},
		{"0.4 of one base unit rounds down", 1, 0.4, 0},
		{"0.5 of one base unit rounds up", 1, 0.5, 1},
		{"fee percent", 10_000, 0.0075, 75},
		{"stake bonus cap", 20_000_000, 0.2, 4_000_000},
		{"zero amount", 0, 1.5, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ScaleRound(tc.amount, tc.rate)
			if got != tc.want {
				t.Errorf("ScaleRound(%d, %v) = %d, want %d", tc.amount, tc.rate, got, tc.want)
			}
		})
	}
}

func TestParseAmount(t *testing.T) {
	ok := []struct {
		in   string
		want int64
	}{
		{"1", 1_000_000},
		{"1.5", 1_500_000},
		{"1.500000", 1_500_000},
		{"0.000001", 1},
		{"0.000000", 0},
		{"0", 0},
		{"12.345678", 12_345_678},
		{"21000000", 21_000_000_000_000}, // full designated cap
	}
	for _, tc := range ok {
		got, err := ParseAmount(tc.in)
		if err != nil {
			t.Errorf("ParseAmount(%q) returned error %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseAmount(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	bad := []string{"-1", "-0.5", "", "abc", "0.0000001", "1.2.3", "1,000"}
	for _, in := range bad {
		if _, err := ParseAmount(in); err == nil {
			t.Errorf("ParseAmount(%q) accepted an invalid amount", in)
		}
	}
}

func TestBaseUnitArithmetic(t *testing.T) {
	// The designated example: 0.000001 + 0.000002 = 0.000003 with no float drift.
	a, _ := ParseAmount("0.000001")
	b, _ := ParseAmount("0.000002")
	sum := a + b
	if sum != 3 {
		t.Fatalf("0.000001 + 0.000002 = %d base units, want 3", sum)
	}
	if got := ToAEVString(sum); got != "0.000003" {
		t.Errorf("ToAEVString(3) = %q, want 0.000003", got)
	}

	// A sum that floats would corrupt: 0.1 + 0.2 != 0.3 in float64, but in
	// base units the addition is exact.
	x, _ := ParseAmount("0.1")
	y, _ := ParseAmount("0.2")
	if x+y != 300_000 {
		t.Errorf("0.1 + 0.2 = %d base units, want 300000", x+y)
	}
}

func TestToAEVString(t *testing.T) {
	cases := []struct {
		base int64
		want string
	}{
		{0, "0.000000"},
		{1, "0.000001"},
		{1_000_000, "1.000000"},
		{500_000, "0.500000"},
		{-500_000, "-0.500000"},
		{21_000_000_000_000, "21000000.000000"},
	}
	for _, tc := range cases {
		if got := ToAEVString(tc.base); got != tc.want {
			t.Errorf("ToAEVString(%d) = %q, want %q", tc.base, got, tc.want)
		}
	}
}

func TestFromAEV(t *testing.T) {
	if got := FromAEV(0.5); got != 500_000 {
		t.Errorf("FromAEV(0.5) = %d, want 500000", got)
	}
	if got := FromAEV(21000000); got != 21_000_000_000_000 {
		t.Errorf("FromAEV(21000000) = %d, want 21000000000000", got)
	}
}

func newTestRecord(fields ...*schema.SchemaField) *models.Record {
	col := &models.Collection{
		Name:   "test_table",
		Type:   models.CollectionTypeBase,
		Schema: schema.NewSchema(fields...),
	}
	return models.NewRecord(col)
}

func TestRecordInt64(t *testing.T) {
	rec := newTestRecord(&schema.SchemaField{Name: "balance", Type: schema.FieldTypeNumber})

	rec.Set("balance", int64(7))
	got, err := RecordInt64(rec, "balance")
	if err != nil || got != 7 {
		t.Errorf("int64 row: got (%d, %v), want (7, nil)", got, err)
	}

	rec.Set("balance", 9)
	got, err = RecordInt64(rec, "balance")
	if err != nil || got != 9 {
		t.Errorf("int row: got (%d, %v), want (9, nil)", got, err)
	}

	// SQLite may hand back an exact integer float; it must convert losslessly.
	rec.Set("balance", float64(12_345_678))
	got, err = RecordInt64(rec, "balance")
	if err != nil || got != 12_345_678 {
		t.Errorf("exact-float row: got (%d, %v), want (12345678, nil)", got, err)
	}

	// A fractional stored value is a data defect and must be refused.
	rec.Set("balance", 1.5)
	if _, err = RecordInt64(rec, "balance"); err == nil {
		t.Error("fractional stored value accepted; want error")
	}
}

func TestMustRecordInt64Panics(t *testing.T) {
	rec := newTestRecord(&schema.SchemaField{Name: "amount", Type: schema.FieldTypeNumber})
	rec.Set("amount", 2.5)
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustRecordInt64 did not panic on a fractional value")
		}
	}()
	MustRecordInt64(rec, "amount")
}

func setupOldShapeDB(t *testing.T) dbx.Builder {
	t.Helper()
	db, err := dbx.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	stmts := []string{
		"CREATE TABLE wallets (balance REAL, locked_balance REAL, staked_balance REAL)",
		"CREATE TABLE transactions (amount REAL, fee REAL)",
		"CREATE TABLE stakes (amount REAL, slash_amount REAL)",
		"CREATE TABLE reward_distributions (amount REAL, base_amount REAL, bonus_amount REAL)",
	}
	for _, s := range stmts {
		if _, err := db.NewQuery(s).Execute(); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}
	return db
}

func TestConvertAmountsToBaseUnitsMigration(t *testing.T) {
	db := setupOldShapeDB(t)

	if _, err := db.NewQuery(
		"INSERT INTO wallets (balance, locked_balance, staked_balance) VALUES (12.345678, 0.000001, 100.5)",
	).Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewQuery(
		"INSERT INTO transactions (amount, fee) VALUES (2.5, 0.0001)",
	).Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewQuery(
		"INSERT INTO stakes (amount, slash_amount) VALUES (1000, 0)",
	).Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewQuery(
		"INSERT INTO reward_distributions (amount, base_amount, bonus_amount) VALUES (10, 8, 2)",
	).Execute(); err != nil {
		t.Fatal(err)
	}

	if err := ConvertAmountsToBaseUnits(db); err != nil {
		t.Fatalf("migration: %v", err)
	}

	// The columns declare REAL affinity (PocketBase number fields), so SQLite
	// hands integers back as float64 holding exact integer values. That is the
	// same shape RecordInt64 must accept; counts stay far below 2^53.
	var wallet struct {
		Balance       float64
		LockedBalance float64
		StakedBalance float64
	}
	if err := db.NewQuery("SELECT balance, locked_balance, staked_balance FROM wallets").One(&wallet); err != nil {
		t.Fatal(err)
	}
	if wallet.Balance != 12_345_678 || wallet.LockedBalance != 1 || wallet.StakedBalance != 100_500_000 {
		t.Errorf("wallets after migration: (%v, %v, %v), want (12345678, 1, 100500000)", wallet.Balance, wallet.LockedBalance, wallet.StakedBalance)
	}

	var tx struct {
		Amount float64
		Fee    float64
	}
	if err := db.NewQuery("SELECT amount, fee FROM transactions").One(&tx); err != nil {
		t.Fatal(err)
	}
	if tx.Amount != 2_500_000 || tx.Fee != 100 {
		t.Errorf("transactions after migration: (%v, %v), want (2500000, 100)", tx.Amount, tx.Fee)
	}

	var stake struct {
		Amount      float64
		SlashAmount float64
	}
	if err := db.NewQuery("SELECT amount, slash_amount FROM stakes").One(&stake); err != nil {
		t.Fatal(err)
	}
	if stake.Amount != 1_000_000_000 || stake.SlashAmount != 0 {
		t.Errorf("stakes after migration: (%v, %v), want (1000000000, 0)", stake.Amount, stake.SlashAmount)
	}

	var reward struct {
		Amount      float64
		BaseAmount  float64
		BonusAmount float64
	}
	if err := db.NewQuery("SELECT amount, base_amount, bonus_amount FROM reward_distributions").One(&reward); err != nil {
		t.Fatal(err)
	}
	if reward.Amount != 10_000_000 || reward.BaseAmount != 8_000_000 || reward.BonusAmount != 2_000_000 {
		t.Errorf("reward_distributions after migration: (%v, %v, %v), want (10000000, 8000000, 2000000)", reward.Amount, reward.BaseAmount, reward.BonusAmount)
	}
}

func TestConvertAmountsRollbackLosesSubUnitPrecision(t *testing.T) {
	db := setupOldShapeDB(t)

	// The rollback divides by 10^6 and rounds to whole AEV, so a base-unit
	// value that is not a whole AEV count loses its fraction: 12345001 base
	// units (12.345001 AEV) comes back as 12 AEV.
	if _, err := db.NewQuery("INSERT INTO wallets (balance, locked_balance, staked_balance) VALUES (12345001, 0, 0)").Execute(); err != nil {
		t.Fatal(err)
	}
	if err := ConvertAmountsToAEV(db); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	var row struct {
		Balance int64
	}
	if err := db.NewQuery("SELECT CAST(balance AS INTEGER) AS balance FROM wallets").One(&row); err != nil {
		t.Fatal(err)
	}
	if row.Balance != 12 {
		t.Errorf("rollback rounded 12345001 base units to %d AEV, want 12", row.Balance)
	}
}

func TestMigrationOnEmptyTablesIsNoOp(t *testing.T) {
	db := setupOldShapeDB(t)
	if err := ConvertAmountsToBaseUnits(db); err != nil {
		t.Fatalf("migration on empty tables: %v", err)
	}
	if err := ConvertAmountsToAEV(db); err != nil {
		t.Fatalf("rollback on empty tables: %v", err)
	}
}