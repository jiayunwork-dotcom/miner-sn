package spectrum

// Comparison reports how two spectra differ in accumulated damage. It is
// used to quantify the effect of a change (more cycles, higher amplitude,
// larger mean stress) on the Palmgren-Miner total.
type Comparison struct {
	// BaselineD and ModifiedD are the two totals.
	BaselineD float64
	ModifiedD float64

	// Delta is ModifiedD - BaselineD.
	Delta float64

	// Ratio is ModifiedD / BaselineD, or 0 when the baseline is zero.
	Ratio float64

	// SameVerdict is true when both spectra share the failure state.
	SameVerdict bool
}

// CompareDamage evaluates two spectra that must share the same material and
// compares their totals. The verdicts are compared so a change that flips
// the part from surviving to failed (or back) is visible.
func CompareDamage(base, modified Case) (Comparison, error) {
	if err := requireSameMaterial(base, modified); err != nil {
		return Comparison{}, err
	}
	bRes, err := ComputeDamage(base)
	if err != nil {
		return Comparison{}, err
	}
	mRes, err := ComputeDamage(modified)
	if err != nil {
		return Comparison{}, err
	}
	comp := Comparison{
		BaselineD:   bRes.TotalD,
		ModifiedD:   mRes.TotalD,
		Delta:       mRes.TotalD - bRes.TotalD,
		SameVerdict: bRes.Failed == mRes.Failed,
	}
	if bRes.TotalD > 0 {
		comp.Ratio = mRes.TotalD / bRes.TotalD
	}
	return comp, nil
}

// requireSameMaterial rejects comparisons across different materials: the
// ultimate strength, the fatigue limit and the Basquin curve must all
// agree, otherwise the comparison mixes unrelated curves.
func requireSameMaterial(a, b Case) error {
	if a.Material.UTS != b.Material.UTS {
		return materialValidation("compare_material_uts",
			"cannot compare spectra with different ultimate strengths %v and %v",
			a.Material.UTS, b.Material.UTS)
	}
	if a.Material.FatigueLimit != b.Material.FatigueLimit {
		return materialValidation("compare_material_se",
			"cannot compare spectra with different fatigue limits %v and %v",
			a.Material.FatigueLimit, b.Material.FatigueLimit)
	}
	if a.Material.Basquin != b.Material.Basquin {
		return materialValidation("compare_material_curve",
			"cannot compare spectra with different Basquin curves")
	}
	return nil
}
