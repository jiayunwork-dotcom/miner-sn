package report

import (
	"fmt"
	"io"
)

// Print writes the rendered damage report to w.
func Print(w io.Writer, r DamageReport) error {
	if w == nil {
		return errNilWriter
	}
	_, err := fmt.Fprint(w, r.Render())
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// PrintfLine is a thin helper for tests and callers that want to append one
// formatted line to the report stream.
func PrintfLine(w io.Writer, format string, args ...interface{}) error {
	if w == nil {
		return errNilWriter
	}
	_, err := fmt.Fprintf(w, format+"\n", args...)
	return err
}

// WriteSeparator emits a horizontal rule of the standard width.
func WriteSeparator(w io.Writer) error {
	if w == nil {
		return errNilWriter
	}
	_, err := fmt.Fprintln(w, separators(0))
	return err
}
