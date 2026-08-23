package spectrum

import (
	"miner-sn/internal/material"
)

// EquivalentBlock is a spectrum block after the Goodman correction: the
// amplitude has been replaced by sigma_a,eq that produces the same life on
// the S-N curve as the original block under its mean stress.
type EquivalentBlock struct {
	// Index is the zero-based position in the original spectrum.
	Index int

	// Amplitude is sigma_a,eq in MPa; zero for sub-limit blocks.
	Amplitude float64

	// Mean echoes the original mean stress.
	Mean float64

	// Cycles echoes the original cycle count.
	Cycles float64

	// Infinite marks a block skipped at the endurance limit.
	Infinite bool
}

// EquivalentSpectrum converts every block of the case into its
// equal-damage symmetric form. Sub-limit blocks keep zero amplitude and are
// flagged Infinite; they contribute nothing to the sum.
func (c Case) EquivalentSpectrum() ([]EquivalentBlock, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	out := make([]EquivalentBlock, 0, len(c.Blocks))
	for i, b := range c.Blocks {
		if b.IsBelowLimit(c.Material) {
			out = append(out, EquivalentBlock{Index: i, Mean: b.Mean, Cycles: b.Cycles, Infinite: true})
			continue
		}
		eq, err := c.Material.EquivalentAmplitude(b.Amplitude, b.Mean)
		if err != nil {
			return nil, err
		}
		out = append(out, EquivalentBlock{
			Index:     i,
			Amplitude: eq,
			Mean:      b.Mean,
			Cycles:    b.Cycles,
		})
	}
	return overlayEquivalent(out), nil
}

// DamagePerCycle returns 1/Nf for an equivalent block, i.e. the damage rate
// of one cycle. Infinite blocks report zero.
func DamagePerCycle(eq EquivalentBlock, mat material.Material) (float64, error) {
	if eq.Infinite {
		return 0, nil
	}
	share, err := mat.CycleShare(eq.Amplitude)
	if err != nil {
		return 0, err
	}
	return share, nil
}
