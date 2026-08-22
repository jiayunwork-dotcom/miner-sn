package material

// ValidationError describes an invalid input or an internal inconsistency
// in the fatigue model. The Code field is a stable machine-readable key;
// the Message carries the values that caused the rejection so a CLI user
// can act on it.
type ValidationError struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return e.Code + ": " + e.Message
}

// Validationf builds a *ValidationError with a format string, mirroring
// fmt.Errorf semantics.
func Validationf(code, format string, args ...interface{}) error {
	return &ValidationError{
		Code:    code,
		Message: sprintf(format, args...),
	}
}

// IsValidationError reports whether err (possibly wrapped) is a validation
// failure rather than an I/O or internal error.
func IsValidationError(err error) bool {
	for err != nil {
		if _, ok := err.(*ValidationError); ok {
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// ValidationCode returns the code of a validation error, or an empty string
// when err is not a validation failure.
func ValidationCode(err error) string {
	for err != nil {
		if v, ok := err.(*ValidationError); ok {
			return v.Code
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return ""
		}
		err = u.Unwrap()
	}
	return ""
}

// IsCode reports whether err carries exactly the given validation code.
func IsCode(err error, code string) bool {
	return ValidationCode(err) == code
}
