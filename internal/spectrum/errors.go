package spectrum

import (
	"miner-sn/internal/material"
)

// ErrEmptySpectrum marks a case with no blocks. The damage evaluation of an
// empty spectrum is well defined (D=0, not failed), so this sentinel is only
// used by callers that explicitly require at least one block.
const ErrEmptySpectrum = spectrumError("spectrum is empty")

// spectrumError is a trivial error type whose message is the string itself.
type spectrumError string

func (e spectrumError) Error() string {
	return string(e)
}

// materialValidation builds a material-style validation error from the
// spectrum layer, so all user-facing failures share one error type.
func materialValidation(code, format string, args ...interface{}) error {
	return material.Validationf(code, format, args...)
}

// GuardNonEmpty rejects an empty spectrum. The CLI uses it so that
// `damage` on a file without blocks fails loudly instead of silently
// reporting zero damage.
func GuardNonEmpty(c Case) error {
	if len(c.Blocks) == 0 {
		return ErrEmptySpectrum
	}
	return nil
}
