// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"net/url"
	"testing"
)

// TestCheckClientURL pins the comparison: path and query must match, the
// fragment does not count, and a URL that does not parse is a mismatch.
func TestCheckClientURL(t *testing.T) {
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
		u, err := url.Parse(tc.token)
		if err != nil {
			t.Fatal(err)
		}
		if got := checkClientURL(u, tc.client) == nil; got != tc.ok {
			t.Errorf("checkClientURL(%q, %q) accepted = %v, want %v", tc.token, tc.client, got, tc.ok)
		}
	}
}
