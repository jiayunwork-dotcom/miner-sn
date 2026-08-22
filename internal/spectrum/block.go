// Package spectrum holds the block load spectrum and the Palmgren-Miner
// damage accumulation. Each block is a constant-amplitude segment with a
// mean stress; damage is summed block by block so the result is independent
// of the loading order.
package spectrum

import (
	"miner-sn/internal/material"
)

// Block is one constant-amplitude segment of the load spectrum.
type Block struct {
	// Amplitude is the stress amplitude sigma_a in MPa.
	Amplitude float64

	// Mean is the mean stress sigma_m in MPa. Tensile means reduce life
	// through the Goodman correction; compressive means extend it.
	Mean float64

	// Cycles is the number of repetitions of this segment.
	Cycles float64
}

// Validate checks a single block against the material's ultimate strength.
// A negative amplitude, a non-positive cycle count or a mean stress at or
// above the ultimate strength are rejected before any life is computed.
func (b Block) Validate(uts float64) error {
	if b.Amplitude < 0 {
		return material.Validationf("amplitude_negative",
			"stress amplitude must not be negative, got %v", b.Amplitude)
	}
	if b.Cycles <= 0 {
		return material.Validationf("cycles_nonpositive",
			"cycle count must be positive, got %v", b.Cycles)
	}
	if uts > 0 && b.Mean >= uts {
		return material.Validationf("mean_at_or_above_uts",
			"mean stress %v reaches or exceeds ultimate strength %v", b.Mean, uts)
	}
	return nil
}

// IsBelowLimit reports whether the block amplitude stays at or below the
// material endurance limit, in which case it contributes no damage.
func (b Block) IsBelowLimit(m material.Material) bool {
	return b.Amplitude <= m.FatigueLimit
}

// String renders the block in a compact form used by reports.
func (b Block) String() string {
	return "sigma_a=" + material.FormatNumber(b.Amplitude, 1) +
		" MPa, sigma_m=" + material.FormatNumber(b.Mean, 1) +
		" MPa, n=" + material.FormatNumber(b.Cycles, 0)
}
