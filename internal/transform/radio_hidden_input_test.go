// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform_test

import (
	"testing"

	"github.com/bilus/bennu/internal/transform"
)

// TestRadioHiddenInput checks the radio transform's output for each spec row.
func TestRadioHiddenInput(t *testing.T) {
	matchCases(t, "testdata/testcases/radio_hidden_input.yaml", transform.RadioHiddenInput)
}
