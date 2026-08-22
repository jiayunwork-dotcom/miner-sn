package material

import "math"

// BasquinModel is the Basquin S-N curve
//
//	sigma_a = SfPrime * (2*Nf)^b
//
// with SfPrime > 0 and b < 0. The amplitude sigma_a is the failure amplitude
// at exactly Nf cycles. Both stress and life are expressed in a consistent
// unit pair (here MPa and cycles).
type BasquinModel struct {
	// SfPrime is the fatigue strength coefficient sigma_f' (MPa).
	SfPrime float64

	// B is the fatigue strength exponent b. It must be strictly negative.
	B float64
}

// Validate rejects a Basquin model whose exponent is non-negative or whose
// coefficient is non-positive. A non-negative exponent would imply that life
// grows with amplitude, which contradicts the fatigue experiment.
func (m BasquinModel) Validate() error {
	if m.SfPrime <= 0 {
		return Validationf("basquin_coefficient_nonpositive",
			"Basquin coefficient sf' must be positive, got %v", m.SfPrime)
	}
	if m.B >= 0 {
		return Validationf("basquin_exponent_nonnegative",
			"Basquin exponent b must be negative, got %v", m.B)
	}
	return nil
}

// LifeAt converts an amplitude into the number of cycles to failure. The
// result is 0.5*(SfPrime/amp)^(1/(-b)), the inverse of the Basquin law.
// The amplitude must be strictly positive; zero or negative amplitudes have
// no defined fatigue life.
func (m BasquinModel) LifeAt(amp float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if amp <= 0 {
		return 0, Validationf("amplitude_nonpositive",
			"amplitude must be positive to compute life, got %v", amp)
	}
	ratio := m.SfPrime / amp
	life := 0.5 * math.Pow(ratio, 1/(-m.B))
	if life <= 0 || math.IsInf(life, 0) || math.IsNaN(life) {
		return 0, Validationf("life_nonpositive",
			"computed life %v is not a positive finite cycle count", life)
	}
	return life, nil
}

// StressAt is the inverse of LifeAt: it returns the failure amplitude at a
// given number of cycles, sigma_a = SfPrime*(2*Nf)^b. The cycle count must
// be strictly positive.
func (m BasquinModel) StressAt(life float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if life <= 0 {
		return 0, Validationf("life_nonpositive",
			"cycle count must be positive to compute stress, got %v", life)
	}
	stress := m.SfPrime * math.Pow(2*life, m.B)
	if stress <= 0 || math.IsInf(stress, 0) || math.IsNaN(stress) {
		return 0, Validationf("stress_invalid",
			"computed amplitude %v is not a positive finite stress", stress)
	}
	return stress, nil
}

// LifeAtFatal is like LifeAt but panics on a model error. It is meant for
// callers that validated the material beforehand; the panic surfaces an
// internal contract violation instead of silently propagating a bad life.
func (m BasquinModel) LifeAtFatal(amp float64) float64 {
	life, err := m.LifeAt(amp)
	if err != nil {
		panic(err)
	}
	return life
}
