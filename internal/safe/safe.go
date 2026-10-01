// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package safe recovers panics and returns them as errors.
package safe

import (
	"fmt"
	"runtime/debug"
)

// PanicError holds a recovered panic's value and stack.
type PanicError struct {
	Value any
	Stack []byte
}

func newPanicError(value any, stack []byte) *PanicError {
	return &PanicError{Value: value, Stack: stack}
}

// Error formats the value and stack as an internal error.
func (e *PanicError) Error() string { return fmt.Sprintf("internal error: %v\n%s", e.Value, e.Stack) }

// Run returns f's error or recovers its panic as a *PanicError.
func Run(f func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = newPanicError(v, debug.Stack())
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
