// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestCheckboxHiddenInput checks the checkbox transform's output for each spec row.
func TestCheckboxHiddenInput(t *testing.T) {
	matchCases(t, "testdata/testcases/checkbox_hidden_input.yaml", transform.CheckboxHiddenInput)
}
