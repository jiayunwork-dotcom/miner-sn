package material

import "math"

// InfiniteLife is the life returned for amplitudes at or below the
// endurance limit. It is represented as +Inf so that 1/Inf contributes
// exactly zero damage in the Miner summation.
var InfiniteLife = math.Inf(1)

// IsInfiniteLife reports whether the amplitude lies at or below the
// endurance limit Se. Such blocks consume no fatigue life regardless of
// how many cycles they repeat.
func (m Material) IsInfiniteLife(amp float64) bool {
	return amp <= m.FatigueLimit
}

// LifeAt returns the number of cycles to failure for an equivalent
// amplitude. A negative amplitude is rejected as unphysical; zero and
// amplitudes at or below the endurance limit yield InfiniteLife; anything
// above it is evaluated through the Basquin curve.
func (m Material) LifeAt(amp float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if amp < 0 {
		return 0, Validationf("amplitude_negative",
			"stress amplitude must not be negative, got %v", amp)
	}
	if m.IsInfiniteLife(amp) {
		return InfiniteLife, nil
	}
	return m.Basquin.LifeAt(amp)
}

// LifeAtStrict applies the endurance limit only below Se: an amplitude
// exactly equal to Se is evaluated by the curve instead of getting infinite
// life. The damage rule S_a <= Se => zero contribution uses IsInfiniteLife;
// this strict variant is exposed for callers that need the boundary value.
func (m Material) LifeAtStrict(amp float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	return m.Basquin.LifeAt(amp)
}

// BlockDamage computes the Miner partial damage n/Nf for a single block.
// An infinite life contributes zero regardless of the cycle count n.
func (m Material) BlockDamage(amp, cycles float64) (float64, error) {
	if cycles <= 0 {
		return 0, Validationf("cycles_nonpositive",
			"cycle count must be positive, got %v", cycles)
	}
	life, err := m.LifeAt(amp)
	if err != nil {
		return 0, err
	}
	if math.IsInf(life, 1) {
		return 0, nil
	}
	d := cycles / life
	if d < 0 || math.IsInf(d, 0) || math.IsNaN(d) {
		return 0, Validationf("damage_invalid",
			"computed damage %v is not a finite non-negative value", d)
	}
	return d, nil
}

// CycleShare is the damage contributed by one cycle at amp, i.e. 1/Nf.
// Equivalent-spectrum re-summation uses this so the per-cycle rate and the
// block-wise Miner path stay on the same S-N curve.
func (m Material) CycleShare(amp float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if amp < 0 {
		return 0, Validationf("amplitude_negative",
			"stress amplitude must not be negative, got %v", amp)
	}
	return applyRateOverlay(amp, m)
}
