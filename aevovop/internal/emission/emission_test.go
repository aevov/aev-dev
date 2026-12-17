package emission

import "testing"

func TestConstantsMatchRecord(t *testing.T) {
	if CapBaseUnits != 21_000_000*1_000_000 {
		t.Errorf("CapBaseUnits = %d, want 21,000,000 AEV at 6 decimals", CapBaseUnits)
	}
	if FirstEpochPoolBaseUnits != 50_000*1_000_000 {
		t.Errorf("FirstEpochPoolBaseUnits = %d, want 50,000 AEV", FirstEpochPoolBaseUnits)
	}
	if EpochBlocks != 100_800 {
		t.Errorf("EpochBlocks = %d, want 100,800", EpochBlocks)
	}
	if HalvingEpochs != 210 {
		t.Errorf("HalvingEpochs = %d, want 210 epochs", HalvingEpochs)
	}
}

func TestHalvingPeriodBoundaries(t *testing.T) {
	cases := []struct {
		epoch int64
		want  int64
	}{
		{0, 0}, {209, 0}, {210, 1}, {419, 1}, {420, 2},
		{1469, 6}, {1470, 7}, {1679, 7}, {1680, 8},
	}
	for _, c := range cases {
		got, err := HalvingPeriod(c.epoch)
		if err != nil {
			t.Fatalf("HalvingPeriod(%d): %v", c.epoch, err)
		}
		if got != c.want {
			t.Errorf("HalvingPeriod(%d) = %d, want %d", c.epoch, got, c.want)
		}
	}
	if _, err := HalvingPeriod(-1); err == nil {
		t.Errorf("negative epoch accepted")
	}
}

// TestPeriodZeroSplitMatchesRecord grades the record's stated distribution:
// 50,000,000,000 base units ÷ 100,800 blocks = 496,031 with remainder 75,200;
// 75,200 blocks carry 496,032 and 25,600 carry 496,031.
func TestPeriodZeroSplitMatchesRecord(t *testing.T) {
	pool, err := EpochPoolBaseUnits(0)
	if err != nil {
		t.Fatalf("EpochPoolBaseUnits(0): %v", err)
	}
	if pool != 50_000_000_000 {
		t.Fatalf("period-0 pool = %d, want 50,000,000,000", pool)
	}
	if base := pool / EpochBlocks; base != 496_031 {
		t.Errorf("base subsidy = %d, want 496,031", base)
	}
	if rem := pool % EpochBlocks; rem != 75_200 {
		t.Errorf("remainder = %d, want 75,200", rem)
	}

	high, err := EpochBlockSubsidy(0, 75_199)
	if err != nil {
		t.Fatalf("EpochBlockSubsidy(0, 75199): %v", err)
	}
	if high != 496_032 {
		t.Errorf("leading-block subsidy = %d, want 496,032", high)
	}
	low, err := EpochBlockSubsidy(0, 75_200)
	if err != nil {
		t.Fatalf("EpochBlockSubsidy(0, 75200): %v", err)
	}
	if low != 496_031 {
		t.Errorf("trailing-block subsidy = %d, want 496,031", low)
	}

	// Every block of the epoch carries the stated amount, and the epoch's
	// subsidies sum to the pool exactly: no remainder, no unassigned units.
	var sum int64
	var highCount, lowCount int64
	for i := int64(0); i < EpochBlocks; i++ {
		s, err := EpochBlockSubsidy(0, i)
		if err != nil {
			t.Fatalf("EpochBlockSubsidy(0, %d): %v", i, err)
		}
		switch s {
		case 496_032:
			highCount++
		case 496_031:
			lowCount++
		default:
			t.Fatalf("block %d carries %d, neither stated amount", i, s)
		}
		sum += s
	}
	if highCount != 75_200 || lowCount != 25_600 {
		t.Errorf("counts = %d high / %d low, want 75,200 / 25,600", highCount, lowCount)
	}
	if sum != pool {
		t.Errorf("epoch sum = %d, want the pool %d", sum, pool)
	}
}

func TestEpochPoolsHalveExactly(t *testing.T) {
	for p := int64(0); p < LastExactHalvingPeriod; p++ {
		cur, err := EpochPoolBaseUnits(p * HalvingEpochs)
		if err != nil {
			t.Fatalf("pool at period %d: %v", p, err)
		}
		next, err := EpochPoolBaseUnits((p + 1) * HalvingEpochs)
		if err != nil {
			t.Fatalf("pool at period %d: %v", p+1, err)
		}
		if 2*next != cur {
			t.Errorf("period %d pool %d is not twice period %d pool %d", p+1, next, p, cur)
		}
	}
	// Period 10 is the last exact pool: 48,828,125 base units.
	last, err := EpochPoolBaseUnits(LastExactHalvingPeriod * HalvingEpochs)
	if err != nil {
		t.Fatalf("pool at period 10: %v", err)
	}
	if last != 48_828_125 {
		t.Errorf("period-10 pool = %d, want 48,828,125", last)
	}
}

func TestFractionalPoolRefuses(t *testing.T) {
	// Period 11 pool is 24,414,062.5 base units: fractional, and the
	// package refuses it rather than rounding.
	if _, err := EpochPoolBaseUnits(11 * HalvingEpochs); err == nil {
		t.Errorf("fractional period-11 pool accepted")
	}
	if _, err := EpochBlockSubsidy(11*HalvingEpochs, 0); err == nil {
		t.Errorf("fractional period block subsidy accepted")
	}
	if _, err := PeriodTotalBaseUnits(11); err == nil {
		t.Errorf("fractional period-11 total accepted")
	}
}

// TestCumulativeTableMatchesRecord grades the record's table cumulative
// column through period 7, in base units.
func TestCumulativeTableMatchesRecord(t *testing.T) {
	want := []int64{
		10_500_000_000_000, // period 0: 10,500,000 AEV
		15_750_000_000_000, // period 1: 15,750,000
		18_375_000_000_000, // period 2: 18,375,000
		19_687_500_000_000, // period 3: 19,687,500
		20_343_750_000_000, // period 4: 20,343,750
		20_671_875_000_000, // period 5: 20,671,875
		20_835_937_500_000, // period 6: 20,835,937.5
		20_917_968_750_000, // period 7: 20,917,968.75
	}
	for p, w := range want {
		got, err := CumulativeIssuedThroughPeriod(int64(p))
		if err != nil {
			t.Fatalf("CumulativeIssuedThroughPeriod(%d): %v", p, err)
		}
		if got != w {
			t.Errorf("cumulative through period %d = %d, want %d", p, got, w)
		}
	}
}

// TestEightHalvingSimulationSumsToCap is the acceptance test for unit 4:
// simulate all 8 halvings and the sum equals the cap to the base unit.
//
// The simulation runs every epoch of periods 0 through 7 at block
// granularity — 1,680 epochs × 100,800 blocks — summing the per-block
// subsidies. That sum is the record's period-7 cumulative exactly. The
// schedule then closes: twice the period-8 total is exactly the
// remaining-to-cap, so issued plus the geometric tail equals 21,000,000 AEV
// with no rounding remainder, all in integer arithmetic.
func TestEightHalvingSimulationSumsToCap(t *testing.T) {
	var simulated int64
	for epoch := int64(0); epoch < 8*HalvingEpochs; epoch++ {
		for i := int64(0); i < EpochBlocks; i++ {
			s, err := EpochBlockSubsidy(epoch, i)
			if err != nil {
				t.Fatalf("EpochBlockSubsidy(%d, %d): %v", epoch, i, err)
			}
			simulated += s
		}
	}
	wantSimulated := int64(20_917_968_750_000)
	if simulated != wantSimulated {
		t.Fatalf("8-halving block simulation = %d base units, want %d", simulated, wantSimulated)
	}

	// The table cumulative agrees with the block-level simulation.
	cumulative, err := CumulativeIssuedThroughPeriod(7)
	if err != nil {
		t.Fatalf("CumulativeIssuedThroughPeriod(7): %v", err)
	}
	if cumulative != simulated {
		t.Fatalf("cumulative %d disagrees with the block simulation %d", cumulative, simulated)
	}

	// Closure: issued plus the exact geometric tail equals the cap.
	remaining, err := RemainingToCap(7)
	if err != nil {
		t.Fatalf("RemainingToCap(7): %v", err)
	}
	tail, err := PeriodTotalBaseUnits(8)
	if err != nil {
		t.Fatalf("PeriodTotalBaseUnits(8): %v", err)
	}
	if 2*tail != remaining {
		t.Fatalf("tail: 2 × period-8 total %d != remaining %d", 2*tail, remaining)
	}
	if simulated+remaining != CapBaseUnits {
		t.Fatalf("simulation %d + remaining %d = %d, want the cap %d", simulated, remaining, simulated+remaining, CapBaseUnits)
	}
	if simulated+2*tail != CapBaseUnits {
		t.Fatalf("simulation %d + tail %d = %d, want the cap %d", simulated, 2*tail, simulated+2*tail, CapBaseUnits)
	}
}

func TestSeriesClosureAtEveryExactPeriod(t *testing.T) {
	// The record's own check: 2 × the period-0 total is the cap.
	period0, err := PeriodTotalBaseUnits(0)
	if err != nil {
		t.Fatalf("PeriodTotalBaseUnits(0): %v", err)
	}
	if 2*period0 != CapBaseUnits {
		t.Errorf("2 × period-0 total %d != cap %d", 2*period0, CapBaseUnits)
	}
	for p := int64(0); p < LastExactHalvingPeriod; p++ {
		ok, err := SeriesClosureFromPeriod(p)
		if err != nil {
			t.Fatalf("SeriesClosureFromPeriod(%d): %v", p, err)
		}
		if !ok {
			t.Errorf("closure identity fails at period %d", p)
		}
	}
}

func TestEpochSumsToPoolForEveryExactPeriod(t *testing.T) {
	// The within-epoch split reproduces the pool exactly at every period
	// whose pool is an integer, not only at period 0.
	for p := int64(0); p <= LastExactHalvingPeriod; p++ {
		pool, err := EpochPoolBaseUnits(p * HalvingEpochs)
		if err != nil {
			t.Fatalf("pool at period %d: %v", p, err)
		}
		var sum int64
		for i := int64(0); i < EpochBlocks; i++ {
			s, err := EpochBlockSubsidy(p*HalvingEpochs, i)
			if err != nil {
				t.Fatalf("subsidy at period %d block %d: %v", p, i, err)
			}
			if s <= 0 {
				t.Fatalf("period %d block %d subsidy %d is not positive", p, i, s)
			}
			sum += s
		}
		if sum != pool {
			t.Errorf("period %d epoch sum %d != pool %d", p, sum, pool)
		}
	}
}

func TestBlockSubsidyAtHeight(t *testing.T) {
	// Height 0 is the first block of epoch 0 and carries the leading-block
	// amount of the first pool.
	s, err := BlockSubsidyAtHeight(0)
	if err != nil {
		t.Fatalf("BlockSubsidyAtHeight(0): %v", err)
	}
	if s != 496_032 {
		t.Errorf("height-0 subsidy = %d, want 496,032", s)
	}
	// Height 100,800 is the first block of epoch 1, same pool, same amount.
	s, err = BlockSubsidyAtHeight(EpochBlocks)
	if err != nil {
		t.Fatalf("BlockSubsidyAtHeight(EpochBlocks): %v", err)
	}
	if s != 496_032 {
		t.Errorf("epoch-1 first-block subsidy = %d, want 496,032", s)
	}
	// The halving fires exactly at epoch 210: height 210 × 100,800.
	h := HalvingEpochs * EpochBlocks
	s, err = BlockSubsidyAtHeight(h)
	if err != nil {
		t.Fatalf("BlockSubsidyAtHeight(%d): %v", h, err)
	}
	epoch, _ := EpochAtHeight(h)
	if epoch != 210 {
		t.Fatalf("height %d maps to epoch %d, want 210", h, epoch)
	}
	pool25k := FirstEpochPoolBaseUnits >> 1
	want := pool25k/EpochBlocks + 1 // leading block of the halved epoch
	if s != want {
		t.Errorf("first subsidy of period 1 = %d, want %d", s, want)
	}
	if _, err := BlockSubsidyAtHeight(-1); err == nil {
		t.Errorf("negative height accepted")
	}
}
