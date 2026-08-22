package report

import (
	"errors"
	"io"
)

// errNilWriter is returned when a rendering helper receives a nil writer.
var errNilWriter = errors.New("report: nil output writer")

// GuardWriter is a convenience for entry points that want a single nil
// check before rendering several lines.
func GuardWriter(w io.Writer) error {
	if w == nil {
		return errNilWriter
	}
	return nil
}
