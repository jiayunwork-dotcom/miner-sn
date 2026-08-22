package report

import (
	"fmt"
	"strings"
)

// renderTable aligns a column-major-free list of rows into an ASCII table.
// Every row must have the same length; columns are padded to the widest
// cell, separated by two spaces and prefixed by two leading spaces.
func renderTable(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	cols := len(rows[0])
	widths := make([]int, cols)
	for _, row := range rows {
		for c := 0; c < cols && c < len(row); c++ {
			if len(row[c]) > widths[c] {
				widths[c] = len(row[c])
			}
		}
	}
	var b strings.Builder
	for _, row := range rows {
		b.WriteString("  ")
		for c, cell := range row {
			b.WriteString(padRight(cell, widths[c]))
			if c < cols-1 {
				b.WriteString("  ")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// separators returns a dashed line of the given width, used to delimit the
// block table from the summary.
func separators(width int) string {
	if width <= 0 {
		width = 64
	}
	return strings.Repeat("-", width)
}

// line wraps a single row with leading/trailing padding.
func line(label, value string) string {
	return fmt.Sprintf("%-28s %s", label, value)
}
