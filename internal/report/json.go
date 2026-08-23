package report

import (
	"encoding/json"
	"fmt"
	"io"
)

// JSONBlock is the machine-readable form of one block row.
type JSONBlock struct {
	Index               int     `json:"index"`
	Amplitude           float64 `json:"sigma_a"`
	Mean                float64 `json:"sigma_m"`
	Cycles              float64 `json:"n"`
	EquivalentAmplitude float64 `json:"sigma_a_eq,omitempty"`
	LifeStr             string  `json:"n_f"`
	Infinite            bool    `json:"infinite"`
	Damage              float64 `json:"d_i"`
}

// JSONMaterial echoes the material parameters used.
type JSONMaterial struct {
	Name         string  `json:"name"`
	UTS          float64 `json:"uts"`
	FatigueLimit float64 `json:"fatigue_limit"`
	SfPrime      float64 `json:"sf_prime"`
	B            float64 `json:"b"`
}

// JSONReport is the full damage result in JSON form. Life is a string
// because an infinite life has no float representation.
type JSONReport struct {
	Source       string       `json:"source"`
	Material     JSONMaterial `json:"material"`
	Blocks       []JSONBlock  `json:"blocks"`
	TotalDamage  float64      `json:"total_damage"`
	Failed       bool         `json:"failed"`
	ResidualLife float64      `json:"residual_life"`
}

// JSON renders the report as indented JSON.
func (r DamageReport) JSON() (string, error) {
	out := JSONReport{
		Source: r.Source,
		Material: JSONMaterial{
			Name:         r.MaterialName,
			UTS:          r.UTS,
			FatigueLimit: r.FatigueLimit,
			SfPrime:      r.SfPrime,
			B:            r.B,
		},
		TotalDamage:  r.TotalD,
		Failed:       r.Failed,
		ResidualLife: r.Residual,
	}
	for _, bl := range r.Blocks {
		jb := JSONBlock{
			Index:     bl.Index,
			Amplitude: bl.Amplitude,
			Mean:      bl.Mean,
			Cycles:    bl.Cycles,
			Infinite:  bl.Infinite,
			Damage:    bl.Damage,
		}
		if bl.Infinite {
			jb.LifeStr = "+Inf"
		} else {
			jb.EquivalentAmplitude = bl.EqAmp
			jb.LifeStr = fmt.Sprintf("%.4e", bl.Life)
		}
		out.Blocks = append(out.Blocks, jb)
	}
	out = overlayJSONEcho(out)
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode JSON report: %w", err)
	}
	return string(data) + "\n", nil
}

// WriteJSON prints the JSON report to w.
func (r DamageReport) WriteJSON(w io.Writer) error {
	text, err := r.JSON()
	if err != nil {
		return err
	}
	if err := GuardWriter(w); err != nil {
		return err
	}
	_, err = fmt.Fprint(w, text)
	return err
}
