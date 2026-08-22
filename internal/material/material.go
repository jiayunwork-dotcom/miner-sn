// Package material models the S-N fatigue properties of a single material:
// the Basquin S-N curve, the two-point log-log fit, the Goodman mean-stress
// correction and the endurance limit. Everything here is shared by the
// block-spectrum damage accumulation in package spectrum.
package material

import "strings"

// Material describes one fatigue material. UTS, FatigueLimit and the
// Basquin model must all refer to the same material; mixing curves from
// different sources silently corrupts the damage estimate.
type Material struct {
	// Name is a free-form identifier used only in reports.
	Name string

	// UTS is the ultimate tensile strength in MPa. It is the denominator
	// of the Goodman correction and the static-fracture threshold.
	UTS float64

	// FatigueLimit is the endurance limit Se in MPa. Any amplitude at or
	// below Se yields infinite life and therefore zero damage.
	FatigueLimit float64

	// Basquin is the S-N curve used to convert an equivalent amplitude
	// into a number of cycles to failure.
	Basquin BasquinModel
}

// New validates every field of the material and returns a ready-to-use
// value. A material with a non-negative exponent, a non-positive ultimate
// strength or a non-positive endurance limit is rejected.
func New(name string, uts, se float64, model BasquinModel) (Material, error) {
	m := Material{Name: name, UTS: uts, FatigueLimit: se, Basquin: model}
	if err := m.Validate(); err != nil {
		return Material{}, err
	}
	return m, nil
}

// Validate checks the material invariants. The Basquin exponent must be
// negative, the ultimate strength and the endurance limit must be strictly
// positive, and the fatigue limit must stay below the ultimate strength.
func (m Material) Validate() error {
	if m.UTS <= 0 {
		return Validationf("material_uts_nonpositive",
			"ultimate tensile strength must be positive, got %v", m.UTS)
	}
	if m.FatigueLimit <= 0 {
		return Validationf("material_se_nonpositive",
			"fatigue limit must be positive, got %v", m.FatigueLimit)
	}
	if m.FatigueLimit >= m.UTS {
		return Validationf("material_se_above_uts",
			"fatigue limit %v must stay below ultimate strength %v", m.FatigueLimit, m.UTS)
	}
	if err := m.Basquin.Validate(); err != nil {
		return err
	}
	return nil
}

// DisplayName returns a printable name, falling back to "unnamed material"
// when the material carries no name.
func (m Material) DisplayName() string {
	if strings.TrimSpace(m.Name) == "" {
		return "unnamed material"
	}
	return strings.TrimSpace(m.Name)
}

// String returns a compact one-line description of the material.
func (m Material) String() string {
	return m.DisplayName() + " (uts=" + FormatNumber(m.UTS, 0) +
		", se=" + FormatNumber(m.FatigueLimit, 0) +
		", sf'=" + FormatNumber(m.Basquin.SfPrime, 0) +
		", b=" + FormatNumber(m.Basquin.B, 3) + ")"
}
