package material

import "math"

// SNPoint is one row of an S-N table: a stress amplitude and the life it
// produces. Life is InfiniteLife for amplitudes at or below the endurance
// limit.
type SNPoint struct {
	Stress     float64
	Life       float64
	BelowLimit bool
}

// SNTableRows is a named table of S-N points.
type SNTableRows struct {
	Material Material
	Rows     []SNPoint
}

// SNTable builds a table of (stress, life) pairs for the material over a
// stress range sampled logarithmically. It is used to inspect a curve
// without re-running a full damage case. Steps must be at least 2.
func (m Material) SNTable(minStress, maxStress float64, steps int) (SNTableRows, error) {
	if err := m.Validate(); err != nil {
		return SNTableRows{}, err
	}
	if minStress <= 0 || maxStress <= 0 {
		return SNTableRows{}, Validationf("stress_nonpositive",
			"table stresses must be positive, got %v and %v", minStress, maxStress)
	}
	if minStress >= maxStress {
		return SNTableRows{}, Validationf("table_range_inverted",
			"table range must satisfy min < max, got min=%v max=%v", minStress, maxStress)
	}
	if steps < 2 {
		return SNTableRows{}, Validationf("table_steps_too_small",
			"table needs at least 2 steps, got %d", steps)
	}

	rows := make([]SNPoint, 0, steps)
	logMin := math.Log(minStress)
	logMax := math.Log(maxStress)
	for i := 0; i < steps; i++ {
		f := float64(i) / float64(steps-1)
		stress := math.Exp(logMin + f*(logMax-logMin))
		life, err := m.LifeAt(stress)
		if err != nil {
			return SNTableRows{}, err
		}
		rows = append(rows, SNPoint{
			Stress:     stress,
			Life:       life,
			BelowLimit: m.IsInfiniteLife(stress),
		})
	}
	return SNTableRows{Material: m, Rows: rows}, nil
}

// RowCount returns the number of rows in the table.
func (t SNTableRows) RowCount() int {
	return len(t.Rows)
}

// FmtLife renders the life of the i-th row, "+Inf" when below the limit.
func (t SNTableRows) FmtLife(i int) string {
	if i < 0 || i >= len(t.Rows) {
		return ""
	}
	r := t.Rows[i]
	if r.BelowLimit {
		return "+Inf"
	}
	return FormatLife(r.Life)
}
