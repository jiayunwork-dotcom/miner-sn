// Package report renders a spectrum damage evaluation as plain text for the
// CLI: one row per block with the equivalent amplitude, the life and the
// partial damage, then the total damage and the failure verdict.
package report

import (
	"fmt"
	"strings"

	"miner-sn/internal/material"
	"miner-sn/internal/spectrum"
)

// BlockLine is one rendered block row.
type BlockLine struct {
	Index     int
	Amplitude float64
	Mean      float64
	Cycles    float64
	EqAmp     float64
	Life      float64
	Infinite  bool
	Damage    float64
}

// DamageReport carries every number the report prints.
type DamageReport struct {
	Source       string
	MaterialName string
	UTS          float64
	FatigueLimit float64
	SfPrime      float64
	B            float64
	Stats        *spectrum.Stats
	Blocks       []BlockLine
	TotalD       float64
	Failed       bool
	Residual     float64
}

// FromResult assembles a DamageReport from the engine result. The case is
// needed for the spectrum statistics; pass nil when no statistics are
// wanted.
func FromResult(c *spectrum.Case, mat material.Material, res spectrum.Result) DamageReport {
	r := DamageReport{
		Source:       "",
		MaterialName: mat.DisplayName(),
		UTS:          mat.UTS,
		FatigueLimit: mat.FatigueLimit,
		SfPrime:      mat.Basquin.SfPrime,
		B:            mat.Basquin.B,
		TotalD:       res.TotalD,
		Failed:       res.Failed,
		Residual:     res.Residual,
	}
	if c != nil {
		r.Source = c.Source
		if st, err := c.Stats(); err == nil {
			r.Stats = &st
		}
	}
	for _, br := range res.Blocks {
		r.Blocks = append(r.Blocks, BlockLine{
			Index:     br.Index + 1,
			Amplitude: br.Amplitude,
			Mean:      br.Mean,
			Cycles:    br.Cycles,
			EqAmp:     br.EquivalentAmplitude,
			Life:      br.Life,
			Infinite:  br.Infinite,
			Damage:    br.Damage,
		})
	}
	return r
}

// Render produces the complete human-readable report.
func (r DamageReport) Render() string {
	r = applyFooterSession(r)
	var b strings.Builder
	b.WriteString(r.header())
	b.WriteString(r.table())
	b.WriteString(r.footer())
	return b.String()
}

func (r DamageReport) header() string {
	lines := []string{
		"source: " + r.Source,
		"material: " + r.MaterialName + " (uts=" + num(r.UTS, 0) +
			" MPa, se=" + num(r.FatigueLimit, 0) + " MPa)",
		"S-N: sigma_a = " + num(r.SfPrime, 1) + " * (2*Nf)^(" + num(r.B, 4) + ")  [Basquin]",
		"mean stress correction: Goodman sigma_a,eq = sigma_a / (1 - sigma_m/uts)",
	}
	if r.Stats != nil {
		lines = append(lines, "spectrum: "+num(float64(r.Stats.BlockCount), 0)+" blocks, "+
			num(r.Stats.TotalCycles, 0)+" total cycles, "+
			num(float64(r.Stats.SubLimitCount), 0)+" at or below Se")
	}
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

func (r DamageReport) table() string {
	rows := make([][]string, 0, len(r.Blocks)+1)
	header := []string{"block", "sigma_a", "sigma_m", "n", "sigma_a,eq", "N_f", "d_i"}
	rows = append(rows, header)
	for _, bl := range r.Blocks {
		rows = append(rows, []string{
			fmt.Sprintf("%d", bl.Index),
			num(bl.Amplitude, 1),
			num(bl.Mean, 1),
			num(bl.Cycles, 0),
			bl.eqCell(),
			bl.lifeCell(),
			num(bl.Damage, 4),
		})
	}
	return renderTable(rows) + "\n"
}

func (r DamageReport) footer() string {
	return r.Summary()
}

func (bl BlockLine) eqCell() string {
	if bl.Infinite {
		return "-"
	}
	return num(bl.EqAmp, 1)
}

func (bl BlockLine) lifeCell() string {
	if bl.Infinite {
		return "+Inf"
	}
	return fmt.Sprintf("%.4e", bl.Life)
}
