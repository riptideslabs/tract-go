package tract

import "errors"

// ErrUnsupported is returned by every call on a platform without a prebuilt
// tract library, or when cgo is disabled.
var ErrUnsupported = errors.New("tract: unsupported platform or cgo disabled")

// ErrClosed is returned when an object is used after Close, or after a call
// that consumed it.
var ErrClosed = errors.New("tract: object is closed or consumed")

// Error is an error reported by tract.
type Error struct {
	// Op is the tract C function that failed.
	Op string
	// Msg is tract's description of the error.
	Msg string
}

func (e *Error) Error() string { return "tract: " + e.Op + ": " + e.Msg }
