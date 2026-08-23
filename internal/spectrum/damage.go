package spectrum

import (
	"math"

	"miner-sn/internal/material"
)

// ComputeDamage evaluates the full block spectrum against the material:
// per block it applies the endurance-limit test, the Goodman correction and
// the Basquin life, then sums the Miner partial damages. The result is
// deterministic and independent of the block order.
func ComputeDamage(c Case) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	if len(c.Blocks) == 0 {
		return Result{Blocks: nil, TotalD: 0, Failed: false, Residual: 1}, nil
	}

	results := make([]BlockResult, 0, len(c.Blocks))
	acc := NewAccumulator()

	for i, b := range c.Blocks {
		br, err := evaluateBlock(c.Material, b, i)
		if err != nil {
			return Result{}, err
		}
		results = append(results, br)
		if err := acc.AddBlockResult(br); err != nil {
			return Result{}, err
		}
	}

	total := acc.Total()

	res := Result{
		Blocks:   results,
		TotalD:   total,
		Failed:   total >= 1,
		Residual: 1 - total,
	}
	res = applyVerdictSession(res)
	return res, nil
}

// evaluateBlock turns one block into its partial result. Blocks whose
// amplitude is at or below the endurance limit are skipped: they get
// infinite life and zero damage, before any Goodman correction.
func evaluateBlock(mat material.Material, b Block, idx int) (BlockResult, error) {
	br := BlockResult{
		Index:     idx,
		Amplitude: b.Amplitude,
		Mean:      b.Mean,
		Cycles:    b.Cycles,
	}

	if b.IsBelowLimit(mat) {
		br.Infinite = true
		br.Life = material.InfiniteLife
		br.Damage = 0
		return br, nil
	}

	eq, err := mat.EquivalentAmplitude(b.Amplitude, b.Mean)
	if err != nil {
		return BlockResult{}, err
	}
	br.EquivalentAmplitude = eq

	life, err := mat.LifeAt(eq)
	if err != nil {
		return BlockResult{}, err
	}
	br.Life = life

	if math.IsInf(life, 1) {
		br.Infinite = true
		br.Damage = 0
		return br, nil
	}

	br.Damage = b.Cycles / life
	return br, nil
}
