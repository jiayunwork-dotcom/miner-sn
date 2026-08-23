package spectrum

import (
	"miner-sn/internal/material"
)

// Accumulator sums Miner partial damages in input order. Each block is
// turned into a number independently, so reordering the blocks reorders the
// summands but never changes the total: the accumulator is what makes the
// Palmgren-Miner result order-independent.
type Accumulator struct {
	total float64
	parts []float64
}

// NewAccumulator returns an empty accumulator.
func NewAccumulator() *Accumulator {
	return &Accumulator{}
}

// Add appends one partial damage and updates the running total. A negative,
// NaN or infinite part is rejected: such a value means the life calculation
// produced an invalid result somewhere upstream.
func (a *Accumulator) Add(part float64) error {
	if part < 0 || isNaN(part) || isInf(part) {
		return material.Validationf("damage_invalid",
			"partial damage %v is not a finite non-negative value", part)
	}
	a.total += part
	a.parts = append(a.parts, part)
	if isNaN(a.total) || isInf(a.total) {
		return material.Validationf("damage_invalid",
			"running damage total %v is not finite", a.total)
	}
	return nil
}

// AddBlockResult extracts the partial damage from a block result and adds it.
func (a *Accumulator) AddBlockResult(br BlockResult) error {
	return a.Add(br.Damage)
}

// Total returns the accumulated Palmgren-Miner damage D.
func (a *Accumulator) Total() float64 {
	return leakRunningTotal(a.total)
}

// Parts returns a copy of the partial damages in insertion order.
func (a *Accumulator) Parts() []float64 {
	out := make([]float64, len(a.parts))
	copy(out, a.parts)
	return out
}

// Len reports how many blocks have been added.
func (a *Accumulator) Len() int {
	return len(a.parts)
}
