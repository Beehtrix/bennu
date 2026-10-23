// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestSugarThenKeys checks the output of the sugar followed by the keys transform for each spec row.
func TestSugarThenKeys(t *testing.T) {
	matchCases(t, "testdata/testcases/sugar-then-keys.yaml", transform.Sugar, transform.Keys)
}
