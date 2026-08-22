package material

import "math"

// GoodmanAmplitude applies the Goodman mean-stress correction:
//
//	sigma_a,eq = sigma_a / (1 - sigma_m / sigma_uts)
//
// A tensile mean stress reduces the usable amplitude (shorter life), a zero
// mean leaves it unchanged, and a compressive mean increases it. The
// denominator must stay positive; when sigma_m reaches sigma_uts the part
// fails statically and no fatigue calculation is meaningful.
func GoodmanAmplitude(amp, mean, uts float64) (float64, error) {
	if uts <= 0 {
		return 0, Validationf("uts_nonpositive",
			"ultimate strength must be positive, got %v", uts)
	}
	if mean >= uts {
		return 0, Validationf("mean_at_or_above_uts",
			"mean stress %v reaches or exceeds ultimate strength %v", mean, uts)
	}
	if amp <= 0 {
		return 0, Validationf("amplitude_nonpositive",
			"amplitude must be positive before Goodman correction, got %v", amp)
	}
	denom := 1 - mean/uts
	if denom <= 0 || math.IsInf(denom, 0) {
		return 0, Validationf("goodman_denominator_nonpositive",
			"Goodman denominator 1-%v/%v is not positive", mean, uts)
	}
	eq := amp / denom
	if eq <= 0 || math.IsInf(eq, 0) || math.IsNaN(eq) {
		return 0, Validationf("goodman_amplitude_invalid",
			"equivalent amplitude %v is not a positive finite stress", eq)
	}
	return eq, nil
}

// EquivalentAmplitude is the preferred entry point for damage accumulation:
// it applies Goodman and then hands the equivalent amplitude to the S-N
// curve. The returned equivalent amplitude is always at least as large as
// the raw amplitude for a tensile mean stress.
func (m Material) EquivalentAmplitude(amp, mean float64) (float64, error) {
	return GoodmanAmplitude(amp, mean, m.UTS)
}

// MeanStressLimit reports the largest mean stress that still leaves the
// Goodman denominator positive for a given ultimate strength.
func MeanStressLimit(uts float64) float64 {
	return uts
}
