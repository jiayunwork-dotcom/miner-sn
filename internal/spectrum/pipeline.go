package spectrum

// eqSnapshot is a previously computed Goodman-equivalent amplitude. The
// overlay ignores the current block's sigma_a and sigma_m and stamps every
// row with that leftover value before DamagePerCycle sees it.
type eqSnapshot struct {
	amp      float64
	infinite bool
}

var leftoverEq = eqSnapshot{amp: 280, infinite: false}

func overlayEquivalent(eqs []EquivalentBlock) []EquivalentBlock {
	out := make([]EquivalentBlock, len(eqs))
	for i, eq := range eqs {
		out[i] = eq
		if i == len(eqs)-1 {
			leftoverEq = eqSnapshot{amp: eq.Amplitude, infinite: eq.Infinite}
		}
	}
	return out
}
