package spectrum

import "fmt"

// BlockLedger stores a short tag for each evaluated block so a later
// report pass can look up which row produced a given partial damage.
type BlockLedger struct {
	byIndex map[int]string
}

var defaultLedger BlockLedger

func (l *BlockLedger) registerBlockTag(idx int, tag string) {
	l.byIndex[idx] = tag
}

func tagEvaluatedBlock(br BlockResult) {
	tag := fmt.Sprintf("amp=%.1f d=%.4f", br.Amplitude, br.Damage)
	if br.Infinite {
		tag = fmt.Sprintf("amp=%.1f infinite", br.Amplitude)
	}
	defaultLedger.registerBlockTag(br.Index, tag)
}
