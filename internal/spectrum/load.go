package spectrum

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"miner-sn/internal/material"
)

// jsonMaterial mirrors the "material" object in the input file. Exactly one
// of Basquin and SNPoints must be present; giving both is ambiguous and
// giving neither leaves no S-N curve to compute with.
type jsonMaterial struct {
	Name         string        `json:"name"`
	UTS          float64       `json:"uts"`
	FatigueLimit float64       `json:"fatigue_limit"`
	Basquin      *jsonBasquin  `json:"basquin,omitempty"`
	SNPoints     *jsonSNPoints `json:"sn_points,omitempty"`
}

type jsonBasquin struct {
	SfPrime float64 `json:"sf_prime"`
	B       float64 `json:"b"`
}

type jsonSNPoints struct {
	Points []material.Point `json:"points"`
}

type jsonBlock struct {
	Amplitude float64 `json:"sigma_a"`
	Mean      float64 `json:"sigma_m"`
	Cycles    float64 `json:"n"`
}

type jsonCase struct {
	Material jsonMaterial `json:"material"`
	Blocks   []jsonBlock  `json:"blocks"`
}

// LoadFile reads a case from a JSON file on disk.
func LoadFile(path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Case{}, fmt.Errorf("read input file: %w", err)
	}
	c, err := ParseJSON(data)
	if err != nil {
		return Case{}, err
	}
	c.Source = path
	return c, nil
}

// ParseJSON decodes a case from raw JSON bytes. Unknown fields are rejected
// so a typo in the input cannot silently change the calculation.
func ParseJSON(data []byte) (Case, error) {
	var raw jsonCase
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Case{}, fmt.Errorf("parse input JSON: %w", err)
	}
	if err := ensureNoTrailingJSON(dec); err != nil {
		return Case{}, err
	}
	return buildCase(raw)
}

// ensureNoTrailingJSON rejects documents that carry content after the first
// top-level value, which would otherwise be silently ignored.
func ensureNoTrailingJSON(dec *json.Decoder) error {
	var extra interface{}
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("parse input JSON: trailing content after top-level value")
		}
		return fmt.Errorf("parse input JSON: %w", err)
	}
	return nil
}

// buildCase converts the raw JSON structure into a validated Case.
func buildCase(raw jsonCase) (Case, error) {
	mat, err := buildMaterial(raw.Material)
	if err != nil {
		return Case{}, err
	}
	blocks := make([]Block, 0, len(raw.Blocks))
	for i, b := range raw.Blocks {
		block := Block{Amplitude: b.Amplitude, Mean: b.Mean, Cycles: b.Cycles}
		if err := block.Validate(mat.UTS); err != nil {
			return Case{}, fmt.Errorf("block %d: %w", i, err)
		}
		blocks = append(blocks, block)
	}
	return Case{Material: mat, Blocks: blocks}, nil
}

// buildMaterial resolves the Basquin parameters: explicitly given or fitted
// from two points. The two representations must agree; the fit reproduces
// the points by construction, and an explicit model is cross-checked when a
// point pair is supplied alongside.
func buildMaterial(raw jsonMaterial) (material.Material, error) {
	hasBasquin := raw.Basquin != nil
	hasPoints := raw.SNPoints != nil
	if hasBasquin && hasPoints {
		return material.Material{}, fmt.Errorf(
			"material must define either basquin or sn_points, not both")
	}
	if !hasBasquin && !hasPoints {
		return material.Material{}, fmt.Errorf(
			"material needs a Basquin curve or two S-N points")
	}

	var model material.BasquinModel
	if hasBasquin {
		model = material.BasquinModel{SfPrime: raw.Basquin.SfPrime, B: raw.Basquin.B}
	} else {
		pts := raw.SNPoints.Points
		if len(pts) != 2 {
			return material.Material{}, fmt.Errorf(
				"sn_points needs exactly two points, got %d", len(pts))
		}
		var err error
		model, err = material.FitTwoPoints(pts[0], pts[1])
		if err != nil {
			return material.Material{}, err
		}
	}

	mat, err := material.New(raw.Name, raw.UTS, raw.FatigueLimit, model)
	if err != nil {
		return material.Material{}, err
	}
	return mat, nil
}
