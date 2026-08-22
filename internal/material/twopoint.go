package material

import "math"

// Point is one measured point on the S-N plane: a failure amplitude S and
// the corresponding number of cycles N.
type Point struct {
	// Stress is the failure amplitude in MPa.
	Stress float64 `json:"s"`

	// Life is the number of cycles to failure at that amplitude.
	Life float64 `json:"n"`
}

// FitTwoPoints fits a Basquin model through two (S, N) points on log-log
// axes. Starting from sigma_a = SfPrime*(2*N)^b:
//
//	log(sigma_a) = log(SfPrime) + b*log(2*N)
//
// the slope b is recovered from the two points
//
//	b = log(S2/S1) / log(N2/N1)
//
// and the intercept then fixes SfPrime = S1/(2*N1)^b. The resulting model
// reproduces both input points when converted back through Basquin.LifeAt,
// so the two representations stay mutually consistent.
func FitTwoPoints(p1, p2 Point) (BasquinModel, error) {
	if p1.Stress <= 0 || p2.Stress <= 0 {
		return BasquinModel{}, Validationf("stress_nonpositive",
			"both fit stresses must be positive, got %v and %v", p1.Stress, p2.Stress)
	}
	if p1.Life <= 0 || p2.Life <= 0 {
		return BasquinModel{}, Validationf("life_nonpositive",
			"both fit lives must be positive, got %v and %v", p1.Life, p2.Life)
	}
	if p1.Life == p2.Life {
		return BasquinModel{}, Validationf("fit_lives_equal",
			"two fit points need distinct lives, both are %v", p1.Life)
	}
	logSlope := math.Log(p2.Stress/p1.Stress) / math.Log(p2.Life/p1.Life)
	if logSlope >= 0 {
		return BasquinModel{}, Validationf("fit_exponent_nonnegative",
			"two-point fit gives exponent %v, expected negative", logSlope)
	}
	model := BasquinModel{SfPrime: p1.Stress / math.Pow(2*p1.Life, logSlope), B: logSlope}
	if err := model.Validate(); err != nil {
		return BasquinModel{}, err
	}
	return model, nil
}

// ValidateFit is a convenience wrapper used by the JSON loader: it checks
// that the raw points are usable and that the fitted exponent is negative,
// so a bad material fails before any block is evaluated.
func ValidateFit(p1, p2 Point) error {
	_, err := FitTwoPoints(p1, p2)
	return err
}

// FitFromPoints returns the Basquin model and also a short textual summary
// of the fitted slope, useful for CLI output when the user supplied points
// instead of explicit Basquin parameters.
func FitFromPoints(p1, p2 Point) (BasquinModel, string, error) {
	model, err := FitTwoPoints(p1, p2)
	if err != nil {
		return BasquinModel{}, "", err
	}
	summary := "sf'=" + FormatNumber(model.SfPrime, 2) +
		", b=" + FormatNumber(model.B, 4) +
		" (fitted from (" + FormatNumber(p1.Stress, 1) + "," +
		FormatNumber(p1.Life, 1) + ") and (" +
		FormatNumber(p2.Stress, 1) + "," + FormatNumber(p2.Life, 1) + "))"
	return model, summary, nil
}
