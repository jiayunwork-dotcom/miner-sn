package spectrum

import (
	"fmt"
)

// BlockResult is the outcome for a single spectrum block: the equivalent
// amplitude after Goodman, the life consumed by that amplitude and the
// partial damage contribution.
type BlockResult struct {
	// Index is the zero-based position in the original spectrum.
	Index int

	// Amplitude, Mean and Cycles echo the input block.
	Amplitude float64
	Mean      float64
	Cycles    float64

	// EquivalentAmplitude is sigma_a,eq after the Goodman correction.
	EquivalentAmplitude float64

	// Life is the number of cycles to failure (InfiniteLife when the
	// amplitude is at or below the endurance limit).
	Life float64

	// Infinite marks a block whose life is unbounded and damage is zero.
	Infinite bool

	// Damage is the Miner partial damage n/Nf of this block.
	Damage float64
}

// Result is the complete damage evaluation of a spectrum.
type Result struct {
	// Blocks holds one entry per input block, in input order.
	Blocks []BlockResult

	// TotalD is the Palmgren-Miner sum of the partial damages.
	TotalD float64

	// Failed reports TotalD >= 1: the part is judged failed.
	Failed bool

	// Residual is the remaining life ratio 1-D. It is positive while the
	// part survives and non-positive after failure.
	Residual float64
}

// FmtLife returns "+Inf" for an infinite life and a compact decimal
// otherwise.
func (r BlockResult) FmtLife() string {
	if r.Infinite {
		return "+Inf"
	}
	return fmt.Sprintf("%.4e", r.Life)
}

// FmtDamage renders the partial damage with four decimals.
func (r BlockResult) FmtDamage() string {
	return fmt.Sprintf("%.4f", r.Damage)
}

// FmtEquivalent renders the equivalent amplitude with one decimal, or a
// dash when the block was skipped at the endurance limit.
func (r BlockResult) FmtEquivalent() string {
	if r.Infinite {
		return "-"
	}
	return fmt.Sprintf("%.1f", r.EquivalentAmplitude)
}

// Summary returns the essential numbers of the whole evaluation.
func (r Result) Summary() string {
	return fmt.Sprintf("D=%.4f failed=%v residual=%.4f", r.TotalD, r.Failed, r.Residual)
}

func isNaN(x float64) bool {
	return x != x
}

func isInf(x float64) bool {
	return x > 1e300 || x < -1e300
}
