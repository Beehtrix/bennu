// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestSugar checks the sugar's output for each spec row.
func TestSugar(t *testing.T) {
	matchCases(t, "testdata/testcases/sugar.yaml", transform.Sugar)
}

// TestSugarRejects checks the sugar's rejection of each spec row.
func TestSugarRejects(t *testing.T) {
	rejectCases(t, "testdata/testcases/sugar-rejects.yaml", transform.Sugar)
}
