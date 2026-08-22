package spectrum

// Spectrum ops used to exercise the Palmgren-Miner invariants: swapping
// block order must not change D, and scaling one block's cycle count must
// scale only that block's partial damage. These helpers build derived
// spectra without mutating the source.

// Clone returns a deep copy of the case, so callers can derive variants
// without aliasing the original block slice.
func Clone(c Case) Case {
	out := c
	out.Blocks = make([]Block, len(c.Blocks))
	copy(out.Blocks, c.Blocks)
	return out
}

// SwapBlocks returns a case with the blocks at i and j exchanged. The
// material and the remaining blocks are untouched.
func SwapBlocks(c Case, i, j int) Case {
	out := Clone(c)
	n := len(out.Blocks)
	if i < 0 || j < 0 || i >= n || j >= n || i == j {
		return out
	}
	out.Blocks[i], out.Blocks[j] = out.Blocks[j], out.Blocks[i]
	return out
}

// ScaleCycles returns a case where the block at index idx repeats factor
// times more often; every other block keeps its cycle count.
func ScaleCycles(c Case, idx int, factor float64) Case {
	out := Clone(c)
	if idx < 0 || idx >= len(out.Blocks) {
		return out
	}
	out.Blocks[idx].Cycles *= factor
	return out
}

// RemoveMean returns a case with every block's mean stress set to zero. It
// is the reference used to check that tensile mean stress never shortens
// life compared with the un-corrected spectrum.
func RemoveMean(c Case) Case {
	out := Clone(c)
	for i := range out.Blocks {
		out.Blocks[i].Mean = 0
	}
	return out
}

// DropSubLimitBlocks removes every block whose amplitude is at or below the
// material endurance limit. The remaining blocks are the only ones that can
// carry damage.
func DropSubLimitBlocks(c Case) Case {
	out := Clone(c)
	filtered := out.Blocks[:0]
	for _, b := range out.Blocks {
		if b.Amplitude <= c.Material.FatigueLimit {
			continue
		}
		filtered = append(filtered, b)
	}
	out.Blocks = filtered
	return out
}
