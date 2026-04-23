package policy

import "fmt"

// Error codes exposed by the domain. They are stable strings so callers can
// branch on them without importing the error variables themselves.
const (
	// ErrCodeInvalidArgument signals that an argument supplied to a
	// constructor or factory is missing or malformed.
	ErrCodeInvalidArgument = "INVALID_ARGUMENT"

	// ErrCodeInvariantViolation signals that a domain invariant was
	// violated (for example, mutating an aggregate into an illegal state).
	ErrCodeInvariantViolation = "INVARIANT_VIOLATION"

	// ErrCodeNotFound signals that a requested entity does not exist.
	ErrCodeNotFound = "NOT_FOUND"
)

// Error is the single error type returned by the policy domain. It carries a
// machine-readable Code, a human-readable Message and an optional wrapped
// cause that can be retrieved with errors.Unwrap.
//
// Callers should branch on Code (using the ErrCode* constants) rather than
// matching on the message text.
type Error struct {
	// Code is one of the ErrCode* constants declared in this package.
	Code string

	// Message is a short, human-readable description of the error.
	Message string

	// Err is the optional underlying cause. It is exposed through
	// Unwrap so that errors.Is / errors.As work as expected.
	Err error
}

// Error returns the formatted representation of the error, including the
// wrapped cause when present.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the wrapped cause, enabling interoperability with
// errors.Is and errors.As.
func (e *Error) Unwrap() error {
	return e.Err
}

// NewError builds an [Error] with the given code and message and no wrapped
// cause.
func NewError(code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// WrapError builds an [Error] with the given code and message that wraps an
// underlying cause. Use it when an external error must be surfaced as a
// domain error without losing its origin.
func WrapError(code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Err: err}
}
