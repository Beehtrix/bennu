// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/testcases"
)

// TestUnusedKey checks the marker of each test case's name against the client's.
func TestUnusedKey(t *testing.T) {
	type testCase struct{ Name, Key string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/unused-key.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			if got := form.UnusedKey(c.Name); got != c.Key {
				t.Errorf("UnusedKey(%q) = %q, want %q", c.Name, got, c.Key)
			}
		})
	}
}
