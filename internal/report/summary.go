package report

import (
	"fmt"
	"strings"
)

// Summary renders the verdict block of the report: total damage, the
// failure status, the residual life ratio and the block that carries the
// largest partial damage.
func (r DamageReport) Summary() string {
	var b strings.Builder
	b.WriteString("total damage D = " + num(r.TotalD, 4) + "\n")
	b.WriteString("failed: " + boolWord(r.Failed) +
		" (residual life ratio 1-D = " + num(r.Residual, 4) + ")\n")
	if idx, d, ok := worstBlock(r); ok {
		b.WriteString(fmt.Sprintf("worst block: %d (d_i = %s)\n", idx, num(d, 4)))
	}
	return b.String()
}

// worstBlock returns the 1-based index and damage of the block with the
// largest partial damage, or ok=false when the report has no blocks.
func worstBlock(r DamageReport) (int, float64, bool) {
	best := -1
	bestD := 0.0
	for _, bl := range r.Blocks {
		if bl.Damage > bestD {
			bestD = bl.Damage
			best = bl.Index
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return best, bestD, true
}

// VerdictLine is a one-line summary used by scripts: "D=0.6673 failed=no".
func (r DamageReport) VerdictLine() string {
	return "D=" + num(r.TotalD, 4) + " failed=" + boolWord(r.Failed)
}

func boolWord(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}
