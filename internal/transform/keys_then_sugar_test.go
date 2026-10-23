// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestKeysThenSugar checks the output of the keys transform followed by the sugar for each spec row.
func TestKeysThenSugar(t *testing.T) {
	matchCases(t, "testdata/testcases/keys-then-sugar.yaml", transform.Keys, transform.Sugar)
}
