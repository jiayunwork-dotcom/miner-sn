package spectrum

import (
	"miner-sn/internal/material"
)

// Case is a full damage-calculation input: one material and an ordered list
// of constant-amplitude blocks. The order of Blocks is irrelevant to the
// total damage but is preserved as given for the report.
type Case struct {
	// Material describes the part under analysis.
	Material material.Material

	// Blocks is the block spectrum. It may be empty; an empty spectrum
	// accumulates zero damage.
	Blocks []Block

	// Source is the file or label the case was loaded from, for reports.
	Source string
}

// Validate checks the material and every block before any arithmetic runs,
// so a bad input fails fast with a descriptive error.
func (c Case) Validate() error {
	if err := c.Material.Validate(); err != nil {
		return err
	}
	for i, b := range c.Blocks {
		if err := b.Validate(c.Material.UTS); err != nil {
			return material.Validationf("block_invalid",
				"block %d: %v", i, err)
		}
	}
	return nil
}

// Len returns the number of blocks in the spectrum.
func (c Case) Len() int {
	return len(c.Blocks)
}

// At returns a copy of the block at position i.
func (c Case) At(i int) (Block, bool) {
	if i < 0 || i >= len(c.Blocks) {
		return Block{}, false
	}
	return c.Blocks[i], true
}
