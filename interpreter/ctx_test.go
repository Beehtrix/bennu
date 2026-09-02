// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"context"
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
		lv := interpreter.NewCtx(context.Background(), tc.pattern, &url.URL{Path: tc.path}, nil, true)
		if got := lv.PathValue(tc.name); got != tc.want {
			t.Errorf("PathValue(%q) over %q and %q = %q, want %q", tc.name, tc.pattern, tc.path, got, tc.want)
		}
	}
}
