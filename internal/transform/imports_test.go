// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestImports checks the imports the two import transforms add for each spec row.
func TestImports(t *testing.T) {
	matchCases(t, "testdata/testcases/imports.yaml", transform.ImportForm, transform.ImportLivegen)
}
