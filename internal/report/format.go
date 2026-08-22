package report

import (
	"fmt"
	"math"
	"strings"
)

// num formats a float with the given number of decimals, trimming trailing
// zeros so the table stays compact. Special values are printed literally.
func num(x float64, digits int) string {
	if math.IsInf(x, 1) {
		return "+Inf"
	}
	if math.IsInf(x, -1) {
		return "-Inf"
	}
	if math.IsNaN(x) {
		return "NaN"
	}
	return trimZeros(fmt.Sprintf("%.*f", digits, x))
}

// trimZeros removes trailing fractional zeros and a dangling decimal point.
func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

// fmtUts renders the ultimate strength with a unit suffix.
func fmtUts(x float64) string {
	return num(x, 0) + " MPa"
}

// fmtDmg renders a damage value with four decimals.
func fmtDmg(x float64) string {
	return num(x, 4)
}
