package material

import "math"

// logLineFit recovers the Basquin line from two points in log-log space.
// It is the shared core of the two-point fit and the interpolation helpers,
// so every entry point stays numerically consistent.
//
//	log(S) = log(Sf') + b*log(2N)
//	b     = (log S2 - log S1) / (log N2 - log N1)
//	logSf = log S1 - b*log(2*N1)
func logLineFit(p1, p2 Point) (b, logSf float64, err error) {
	if p1.Stress <= 0 || p2.Stress <= 0 {
		return 0, 0, Validationf("stress_nonpositive",
			"both fit stresses must be positive, got %v and %v", p1.Stress, p2.Stress)
	}
	if p1.Life <= 0 || p2.Life <= 0 {
		return 0, 0, Validationf("life_nonpositive",
			"both fit lives must be positive, got %v and %v", p1.Life, p2.Life)
	}
	if p1.Life == p2.Life {
		return 0, 0, Validationf("fit_lives_equal",
			"two fit points need distinct lives, both are %v", p1.Life)
	}
	b = math.Log(p2.Stress/p1.Stress) / math.Log(p2.Life/p1.Life)
	if b >= 0 {
		return 0, 0, Validationf("fit_exponent_nonnegative",
			"two-point fit gives exponent %v, expected negative", b)
	}
	logSf = math.Log(p1.Stress) - b*math.Log(2*p1.Life)
	if !isFinite(logSf) {
		return 0, 0, Validationf("fit_intercept_invalid",
			"fitted intercept log(sf')=%v is not finite", logSf)
	}
	return b, logSf, nil
}

// InterpolateLife performs the log-log interpolation directly: it fits the
// line through p1 and p2 and returns the life at the given stress. For a
// stress beyond the fitted range the line is extrapolated, which is the
// standard behaviour of the Basquin model.
func InterpolateLife(p1, p2 Point, stress float64) (float64, error) {
	b, logSf, err := logLineFit(p1, p2)
	if err != nil {
		return 0, err
	}
	if stress <= 0 {
		return 0, Validationf("amplitude_nonpositive",
			"stress must be positive to interpolate life, got %v", stress)
	}
	logLife := (math.Log(stress) - logSf) / b
	life := 0.5 * math.Exp(logLife)
	if !isFinite(life) || life <= 0 {
		return 0, Validationf("life_invalid",
			"interpolated life %v is not a positive finite cycle count", life)
	}
	return life, nil
}

// InterpolateStress is the inverse of InterpolateLife: the stress at a
// given life on the log-log line through the two points.
func InterpolateStress(p1, p2 Point, life float64) (float64, error) {
	b, logSf, err := logLineFit(p1, p2)
	if err != nil {
		return 0, err
	}
	if life <= 0 {
		return 0, Validationf("life_nonpositive",
			"cycle count must be positive to interpolate stress, got %v", life)
	}
	stress := math.Exp(logSf + b*math.Log(2*life))
	if !isFinite(stress) || stress <= 0 {
		return 0, Validationf("stress_invalid",
			"interpolated stress %v is not a positive finite value", stress)
	}
	return stress, nil
}

// InterpolatedModel returns the Basquin model that the two points define,
// identical to FitTwoPoints. It exists so callers can interpolate through
// the model API instead of carrying the raw points around.
func InterpolatedModel(p1, p2 Point) (BasquinModel, error) {
	b, logSf, err := logLineFit(p1, p2)
	if err != nil {
		return BasquinModel{}, err
	}
	model := BasquinModel{SfPrime: math.Exp(logSf), B: b}
	if err := model.Validate(); err != nil {
		return BasquinModel{}, err
	}
	return model, nil
}
