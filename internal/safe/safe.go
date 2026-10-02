// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package safe recovers panics and returns them as errors.
package safe

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// PanicError holds the recovered value, the stack as text and the stack's
// program counters in PCs.
type PanicError struct {
	Value any
	Stack []byte
	PCs   []uintptr
}

// newPanicError records value and captures the stack and program counters.
// The counters start at its caller, the deferred function that recovered.
func newPanicError(value any) *PanicError {
	pcs := make([]uintptr, 64)
	return &PanicError{Value: value, Stack: debug.Stack(), PCs: pcs[:runtime.Callers(2, pcs)]}
}

// Error formats the value and stack as an internal error.
func (e *PanicError) Error() string { return fmt.Sprintf("internal error: %v\n%s", e.Value, e.Stack) }

// Run returns f's error or recovers its panic as a *PanicError.
func Run(f func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = newPanicError(v)
		}
	}()
	return f()
}

// Go calls Run(f) in a new goroutine and returns a channel for the result.
// The channel receives exactly one result, including nil, then closes.
func Go(f func() error) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- Run(f)
		close(done)
	}()
	return done
}
