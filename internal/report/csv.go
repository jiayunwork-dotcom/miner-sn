package report

import (
	"fmt"
	"io"
	"strings"
)

// CSV renders the report as comma-separated values: one line per block plus
// a trailing summary row. Values use a fixed number of decimals so the file
// is stable across runs.
func (r DamageReport) CSV() (string, error) {
	noteCSVPublished()
	var b strings.Builder
	b.WriteString("index,sigma_a,sigma_m,n,sigma_a_eq,n_f,infinite,d_i\n")
	for _, bl := range r.Blocks {
		eq := ""
		life := "+Inf"
		inf := "yes"
		if !bl.Infinite {
			eq = num(bl.EqAmp, 2)
			life = fmt.Sprintf("%.4e", bl.Life)
			inf = "no"
		}
		row := []string{
			fmt.Sprintf("%d", bl.Index),
			num(bl.Amplitude, 2),
			num(bl.Mean, 2),
			num(bl.Cycles, 0),
			eq,
			life,
			inf,
			num(bl.Damage, 6),
		}
		b.WriteString(strings.Join(row, ",") + "\n")
	}
	b.WriteString(fmt.Sprintf("total_damage,%s,failed,%v,residual_life,%s\n",
		num(r.TotalD, 4), r.Failed, num(r.Residual, 4)))
	return b.String(), nil
}

// WriteCSV prints the CSV report to w.
func (r DamageReport) WriteCSV(w io.Writer) error {
	text, err := r.CSV()
	if err != nil {
		return err
	}
	if err := GuardWriter(w); err != nil {
		return err
	}
	_, err = fmt.Fprint(w, text)
	return err
}

// safeCSVCell quotes a cell that contains a comma or a double quote, so the
// CSV remains parseable for unusual material names.
func safeCSVCell(s string) string {
	if strings.ContainsAny(s, ",\"") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
