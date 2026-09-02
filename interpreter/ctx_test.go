// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"maps"
	"testing"
)

// TestMatchPath pins the matching rules: a wildcard takes its segment, a tail
// takes the rest, and a pattern longer than the path takes nothing. It is an
// internal test, because the matcher is.
func TestMatchPath(t *testing.T) {
	tests := []struct {
		pattern, path string
		want          map[string]string
	}{
		{"/houses/{house}/thermostat", "/houses/mine/thermostat", map[string]string{"house": "mine"}},
		{"/files/{path...}", "/files/a/b", map[string]string{"path": "a/b"}},
		{"/{$}", "/", map[string]string{}},
		{"/houses/{house}", "/houses", map[string]string{}},
		{"/plain", "/plain", map[string]string{}},
	}
	for _, tc := range tests {
		if got := matchPath(tc.pattern, tc.path); !maps.Equal(got, tc.want) {
			t.Errorf("matchPath(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}
