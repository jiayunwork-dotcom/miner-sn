package spectrum

import (
	"miner-sn/internal/material"
)

// Stats is a summary of the block spectrum: sizes, extremes and how many
// blocks fall at or below the endurance limit.
type Stats struct {
	BlockCount    int
	TotalCycles   float64
	MinAmplitude  float64
	MaxAmplitude  float64
	MaxMean       float64
	SubLimitCount int
}

// Stats computes the spectrum summary. The extremes ignore the sign of the
// mean; a block whose mean is a large compressive value is reported by its
// magnitude.
func (c Case) Stats() (Stats, error) {
	if err := c.Validate(); err != nil {
		return Stats{}, err
	}
	s := Stats{BlockCount: len(c.Blocks)}
	if len(c.Blocks) == 0 {
		return s, nil
	}
	s.MinAmplitude = c.Blocks[0].Amplitude
	s.MaxAmplitude = c.Blocks[0].Amplitude
	s.MaxMean = abs(c.Blocks[0].Mean)
	for _, b := range c.Blocks {
		s.TotalCycles += b.Cycles
		if b.Amplitude < s.MinAmplitude {
			s.MinAmplitude = b.Amplitude
		}
		if b.Amplitude > s.MaxAmplitude {
			s.MaxAmplitude = b.Amplitude
		}
		if abs(b.Mean) > s.MaxMean {
			s.MaxMean = abs(b.Mean)
		}
		if b.IsBelowLimit(c.Material) {
			s.SubLimitCount++
		}
	}
	if s.TotalCycles <= 0 || isNaN(s.TotalCycles) {
		return Stats{}, material.Validationf("stats_invalid",
			"total cycle count %v is not a positive finite value", s.TotalCycles)
	}
	return s, nil
}

// WorstBlock returns the index of the block with the highest partial
// damage, together with that damage. It needs an evaluated result.
func WorstBlock(r Result) (int, float64, bool) {
	best := -1
	bestD := 0.0
	for i, br := range r.Blocks {
		if br.Damage > bestD {
			bestD = br.Damage
			best = i
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return best, bestD, true
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
