// Package emission implements the AevCoin emission schedule exactly as the
// designated record states it: EMISSION.md and aevcoin-waterchain.md
// section 5, designated 2026-12-12. Every amount is an integer count of base
// units at 6 decimals; no float touches a schedule value.
//
// Constants: cap 21,000,000 AEV; first epoch pool 50,000 AEV; epoch length
// 100,800 blocks; halving interval 210 epochs; block interval 6 seconds.
//
// Two arithmetic facts shape this package, both stated here so a reader can
// re-derive them:
//
//  1. 50,000,000,000 base units factor as 2^10 × 5^11, so the epoch pool is
//     an exact integer through halving period 10 and fractional from period
//     11 on. EpochPoolBaseUnits refuses a fractional pool instead of
//     rounding it: the record's closure is the infinite series limit, and a
//     rounded pool would silently change the supply curve.
//  2. The closure is exact in integers. The remaining-to-cap after period k
//     is 21,000,000,000,000 / 2^(k+1) base units, and twice the period k+1
//     total is the same number. SeriesClosureFromPeriod checks that identity
//     with integer equality, which is the record's own check: sum over k of
//     210 epochs × 50,000 AEV / 2^k = 2 × 10,500,000 = 21,000,000 = the cap.
package emission

import "fmt"

const (
	// CapBaseUnits is the supply cap: 21,000,000 AEV at 6 decimals.
	CapBaseUnits int64 = 21_000_000_000_000

	// FirstEpochPoolBaseUnits is the first epoch pool: 50,000 AEV.
	FirstEpochPoolBaseUnits int64 = 50_000_000_000

	// EpochBlocks is the epoch length: 100,800 blocks, 7 days at 6 seconds.
	EpochBlocks int64 = 100_800

	// HalvingEpochs is the halving interval: 210 epochs, 4.02 years. The
	// record rules out 210,000 (Bitcoin's block count) because it issues
	// 500 times the cap before the first halving.
	HalvingEpochs int64 = 210

	// LastExactHalvingPeriod is the last period whose epoch pool is an
	// integer number of base units: 50,000,000,000 = 2^10 × 5^11.
	LastExactHalvingPeriod int64 = 10
)

// HalvingPeriod returns the halving period an epoch belongs to: period k
// covers epochs [k×210, (k+1)×210). Negative epochs are refused.
func HalvingPeriod(epoch int64) (int64, error) {
	if epoch < 0 {
		return 0, fmt.Errorf("epoch must not be negative: %d", epoch)
	}
	return epoch / HalvingEpochs, nil
}

// EpochAtHeight returns the epoch containing a block height. The height is
// the chain's block index from genesis.
func EpochAtHeight(height int64) (int64, error) {
	if height < 0 {
		return 0, fmt.Errorf("height must not be negative: %d", height)
	}
	return height / EpochBlocks, nil
}

// EpochPoolBaseUnits returns the epoch's issuance pool in base units. It is
// exact for halving periods 0 through LastExactHalvingPeriod and refuses a
// period whose pool is fractional, naming the period and the granularity
// limit.
func EpochPoolBaseUnits(epoch int64) (int64, error) {
	period, err := HalvingPeriod(epoch)
	if err != nil {
		return 0, err
	}
	if period > LastExactHalvingPeriod {
		return 0, fmt.Errorf("halving period %d: the epoch pool %d/%d is fractional in base units; the schedule's integer granularity ends at period %d and the record closes at the series limit, not at a finite epoch",
			period, FirstEpochPoolBaseUnits, 1<<uint(period), LastExactHalvingPeriod)
	}
	// The division is exact for period ≤ 10, so the shift loses nothing.
	return FirstEpochPoolBaseUnits >> uint(period), nil
}

// EpochBlockSubsidy returns the base units one block of an epoch carries.
// The record's within-epoch distribution for the first pool: 50,000,000,000
// base units ÷ 100,800 blocks = 496,031 with remainder 75,200, so 75,200
// blocks carry 496,032 and 25,600 carry 496,031, summing to the pool exactly
// with no unassigned units. The record states the counts and not which
// blocks carry the extra unit; the rule fixed here is the leading blocks of
// each epoch: block index within the epoch below the remainder carries the
// extra unit. blockIdxInEpoch is the block's position within its epoch
// (height mod EpochBlocks).
func EpochBlockSubsidy(epoch, blockIdxInEpoch int64) (int64, error) {
	pool, err := EpochPoolBaseUnits(epoch)
	if err != nil {
		return 0, err
	}
	if blockIdxInEpoch < 0 || blockIdxInEpoch >= EpochBlocks {
		return 0, fmt.Errorf("block index within epoch must be 0..%d, got %d", EpochBlocks-1, blockIdxInEpoch)
	}
	base := pool / EpochBlocks
	remainder := pool % EpochBlocks
	if blockIdxInEpoch < remainder {
		return base + 1, nil
	}
	return base, nil
}

// BlockSubsidyAtHeight returns the base units a block at a chain height
// carries, mapping the height to its epoch and position within it.
func BlockSubsidyAtHeight(height int64) (int64, error) {
	epoch, err := EpochAtHeight(height)
	if err != nil {
		return 0, err
	}
	return EpochBlockSubsidy(epoch, height%EpochBlocks)
}

// PeriodTotalBaseUnits returns the total the halving period issues:
// 210 epochs × the period's pool. Exact for periods 0 through
// LastExactHalvingPeriod.
func PeriodTotalBaseUnits(period int64) (int64, error) {
	if period < 0 || period > LastExactHalvingPeriod {
		return 0, fmt.Errorf("period must be 0..%d, got %d", LastExactHalvingPeriod, period)
	}
	pool := FirstEpochPoolBaseUnits >> uint(period)
	return HalvingEpochs * pool, nil
}

// CumulativeIssuedThroughPeriod returns the sum of period totals 0 through
// period, exact in base units. The record's table cumulative column is this
// function × 1,000,000 base units per AEV, and every value through period 7
// is an integer number of AEV as the table prints it.
func CumulativeIssuedThroughPeriod(period int64) (int64, error) {
	var total int64
	for p := int64(0); p <= period; p++ {
		t, err := PeriodTotalBaseUnits(p)
		if err != nil {
			return 0, err
		}
		total += t
	}
	return total, nil
}

// RemainingToCap returns the base units still issuable after a period:
// the cap minus everything issued through it.
func RemainingToCap(period int64) (int64, error) {
	issued, err := CumulativeIssuedThroughPeriod(period)
	if err != nil {
		return 0, err
	}
	return CapBaseUnits - issued, nil
}

// SeriesClosureFromPeriod checks the record's closure identity at a period:
// twice the next period's total equals exactly the remaining-to-cap. This is
// the finite statement of the infinite series — the geometric tail from
// period k+1 onward sums to the remaining, and the integer equality proves
// the schedule closes at 21,000,000 AEV with no rounding remainder.
func SeriesClosureFromPeriod(period int64) (bool, error) {
	nextTotal, err := PeriodTotalBaseUnits(period + 1)
	if err != nil {
		return false, err
	}
	remaining, err := RemainingToCap(period)
	if err != nil {
		return false, err
	}
	return 2*nextTotal == remaining, nil
}
