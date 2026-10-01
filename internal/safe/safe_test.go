// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package safe_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bilus/live-templ/internal/safe"
)

// TestRunReturnsTheError checks that Run preserves the function's error.
func TestRunReturnsTheError(t *testing.T) {
	want := errors.New("failed")
	if err := safe.Run(func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("Run = %v, want %v", err, want)
	}
}

// TestRunTurnsAPanicIntoAnError checks the recovered panic's value and stack.
func TestRunTurnsAPanicIntoAnError(t *testing.T) {
	err := safe.Run(func() error { panic("boom") })
	var p *safe.PanicError
	if !errors.As(err, &p) || p.Value != "boom" || !strings.Contains(string(p.Stack), "TestRunTurnsAPanicIntoAnError") {
		t.Fatalf("Run = %v, want a PanicError for boom with this test in its stack", err)
	}
}

// TestGoDeliversTheResultOnce checks that Go sends one result and closes the channel.
func TestGoDeliversTheResultOnce(t *testing.T) {
	done := safe.Go(func() error { panic("boom") })
	if err := <-done; err == nil {
		t.Fatal("Go delivered no error for a panic")
	}
	if _, open := <-done; open {
		t.Fatal("Go's channel stayed open")
	}
}
