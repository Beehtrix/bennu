// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/internal/testcases"
)

// TestKeySegment checks the escaped form of each key.
func TestKeySegment(t *testing.T) {
	type testCase struct{ Description, Key, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/key-segment.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			if got := component.KeySegment(c.Key); got != c.Expected {
				t.Errorf("KeySegment(%q) = %q, want %q", c.Key, got, c.Expected)
			}
		})
	}
}

// TestRowIDJoinsTheKeys checks two joined keys and a slash escaped within one.
func TestRowIDJoinsTheKeys(t *testing.T) {
	if got := component.RowID("Rows", 2, "a/b"); got != "Rows[2][a%2Fb]" {
		t.Fatalf("RowID gave %q, want Rows[2][a%%2Fb]", got)
	}
}

// TestKeySegmentFormatsAnInt checks a key that is not a string.
func TestKeySegmentFormatsAnInt(t *testing.T) {
	if got := component.KeySegment(42); got != "42" {
		t.Fatalf("KeySegment(42) = %q, want 42", got)
	}
}
