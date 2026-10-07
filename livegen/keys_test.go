// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen_test

import (
	"testing"

	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/livegen"
)

// TestRowIDEscapesEachKey checks the row id of each key.
func TestRowIDEscapesEachKey(t *testing.T) {
	type testCase struct{ Description, Key, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/row-id-key.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			if got := livegen.RowID("Items", c.Key); got != c.Expected {
				t.Errorf("RowID(Items, %q) = %q, want %q", c.Key, got, c.Expected)
			}
		})
	}
}

// TestRowIDJoinsTheKeys checks two joined keys and a slash escaped within one.
func TestRowIDJoinsTheKeys(t *testing.T) {
	if got := livegen.RowID("Rows", 2, "a/b"); got != "Rows[2][a%2Fb]" {
		t.Fatalf("RowID gave %q, want Rows[2][a%%2Fb]", got)
	}
}

// TestRowIDFormatsAnInt checks a key that is not a string.
func TestRowIDFormatsAnInt(t *testing.T) {
	if got := livegen.RowID("Rows", 42); got != "Rows[42]" {
		t.Fatalf("RowID(Rows, 42) = %q, want Rows[42]", got)
	}
}
