package material

import (
	"fmt"
	"math"
)

// sprintf is a small indirection so package code reads uniformly whether it
// uses fmt.Sprintf directly or through this helper.
func sprintf(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}

// FormatNumber renders a float without scientific notation when it fits in
// the requested digits, and with exponent notation otherwise. It is shared
// by report rendering and by the validation messages.
func FormatNumber(x float64, digits int) string {
	if isInt(x) && digits <= 0 {
		return fmt.Sprintf("%.0f", x)
	}
	return fmt.Sprintf("%.*f", digits, x)
}

// FormatLife renders a life value: "+Inf" for an infinite life, otherwise a
// fixed-width decimal.
func FormatLife(x float64) string {
	if isPosInf(x) {
		return "Inf"
	}
	return fmt.Sprintf("%.2e", x)
}

// FormatDamage renders a damage contribution with enough digits to see the
// scaling behaviour used by the tests.
func FormatDamage(x float64) string {
	return fmt.Sprintf("%.4f", x)
}

func isInt(x float64) bool {
	return x == float64(int64(x))
}

func isPosInf(x float64) bool {
	return x > 1e300
}

// isFinite reports whether x is neither NaN nor an infinity.
func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
