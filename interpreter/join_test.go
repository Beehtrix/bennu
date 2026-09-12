// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestJoinChecksTheClientURL checks a join compares the path and query string with
// the token's.
func TestJoinChecksTheClientURL(t *testing.T) {
	tests := []struct {
		token, client string
		ok            bool
	}{
		{"/hello", "http://x/hello", true},
		{"/hello?a=1", "http://x/hello?a=1", true},
		{"/hello", "http://x/hello#top", true},
		{"/hello", "http://x/other", false},
		{"/hello?a=1", "http://x/hello?a=2", false},
		{"/hello", "http://x/hello/", false},
		{"/hello", "://bad", false},
	}
	for _, tc := range tests {
		s := interpreter.New(&lifetimePage{})
		effects, dead := s.Handle(interpreter.Join{URL: tc.token, ClientURL: tc.client})
		if got := !dead; got != tc.ok {
			t.Errorf("join with token %q and client %q accepted = %v, want %v", tc.token, tc.client, got, tc.ok)
		}
		if !tc.ok && !crashed(effects) {
			t.Errorf("join with token %q and client %q replied %+v, want a crash", tc.token, tc.client, effects)
		}
	}
}
