// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"testing"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
)

// TestJoinChecksTheClientURL pins the comparison through a join: path and query must match, the
// fragment does not count, and a URL that does not parse is a mismatch.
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
		frames, dead := s.Handle(message.Join{Topic: "t", URL: tc.token, ClientURL: tc.client})
		if got := !dead; got != tc.ok {
			t.Errorf("join with token %q and client %q accepted = %v, want %v", tc.token, tc.client, got, tc.ok)
		}
		if !tc.ok && (len(frames) != 1 || frames[0].Event != "phx_error") {
			t.Errorf("join with token %q and client %q answered %+v, want one phx_error", tc.token, tc.client, frames)
		}
	}
}
