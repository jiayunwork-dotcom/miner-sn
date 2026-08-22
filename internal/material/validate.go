package material

import "math"

// CrossCheckOptions configures the consistency check between an explicit
// Basquin model and a pair of S-N points.
type CrossCheckOptions struct {
	// Tolerance is the maximum relative deviation between the life
	// predicted by the model and the life given in the points.
	Tolerance float64
}

// DefaultCrossCheck returns the default consistency tolerance (0.1%).
func DefaultCrossCheck() CrossCheckOptions {
	return CrossCheckOptions{Tolerance: 1e-3}
}

// CrossCheckModel verifies that the given Basquin model reproduces the two
// supplied (S, N) points within tolerance. This is the "two-point fit must
// agree with the Basquin form" rule: whichever representation the user
// provides, the computed lives must not drift.
func CrossCheckModel(model BasquinModel, p1, p2 Point, opt CrossCheckOptions) error {
	if opt.Tolerance <= 0 {
		opt = DefaultCrossCheck()
	}
	if err := model.Validate(); err != nil {
		return err
	}
	if p1.Stress <= 0 || p2.Stress <= 0 || p1.Life <= 0 || p2.Life <= 0 {
		return Validationf("fit_point_nonpositive",
			"cross-check points must have positive stress and life")
	}
	points := []Point{p1, p2}
	for i, p := range points {
		got, err := model.LifeAt(p.Stress)
		if err != nil {
			return err
		}
		rel := math.Abs(got-p.Life) / p.Life
		if rel > opt.Tolerance {
			return Validationf("fit_inconsistent",
				"model life %v for point %d deviates %v from given life %v",
				FormatLife(got), i, rel, p.Life)
		}
	}
	return nil
}

// ValidateMaterialShape checks the material fields that do not belong to
// the S-N curve itself: names may be empty but strength and limit must be
// coherent. It is used by the loader before any block is processed.
func ValidateMaterialShape(m Material) error {
	return m.Validate()
}

// ApproxEqual reports whether two numbers agree within a relative tolerance.
// It is used by invariant tests to assert order independence and linearity
// of the damage accumulation.
func ApproxEqual(a, b, tol float64) bool {
	if a == b {
		return true
	}
	scale := math.Max(math.Abs(a), math.Abs(b))
	if scale == 0 {
		return a == b
	}
	return math.Abs(a-b)/scale <= tol
}
