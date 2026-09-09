// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"net/url"
	"testing"

	"github.com/bilus/live-templ/interpreter"
)

// TestPathValue pins the matching rules: a wildcard takes its segment, a tail
// takes the rest, and a pattern longer than the path takes nothing. It reads
// through =PathValue=, as a mount does, so the ={$}= guard has no row: through
// the accessor, a =$= key with an empty value and no key read the same.
func TestPathValue(t *testing.T) {
	tests := []struct {
		pattern, path, name, want string
	}{
		{"/houses/{house}/thermostat", "/houses/mine/thermostat", "house", "mine"},
		{"/files/{path...}", "/files/a/b", "path", "a/b"},
		{"/houses/{house}", "/houses", "house", ""},
		{"/plain", "/plain", "x", ""},
	}
	for _, tc := range tests {
		lv := interpreter.NewCtx(t.Context(), tc.pattern, &url.URL{Path: tc.path}, nil, true)
		if got := lv.PathValue(tc.name); got != tc.want {
			t.Errorf("PathValue(%q) over %q and %q = %q, want %q", tc.name, tc.pattern, tc.path, got, tc.want)
		}
	}
}

// TestWithIDJoinsTheIDs checks a nested ctx's id is the ids joined by slashes,
// the page's is empty, and =WithID= leaves its receiver as it was.
func TestWithIDJoinsTheIDs(t *testing.T) {
	page := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	left := page.WithID("Left")
	if got := left.WithID("Inner").ID(); got != "Left/Inner" {
		t.Fatalf("WithID twice gave %q, want Left/Inner", got)
	}
	if page.ID() != "" || left.ID() != "Left" {
		t.Fatalf("WithID changed its receiver: page %q, left %q", page.ID(), left.ID())
	}
}

// TestWithIDRejectsASeparator checks an id with a slash panics, since the event
// name could not be split back.
func TestWithIDRejectsASeparator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("WithID accepted an id with a slash")
		}
	}()
	interpreter.NewCtx(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true).WithID("a/b")
}
