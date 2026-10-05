// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import "testing"

// TestConds checks the generated conditional code against each case's expected fragment.
func TestConds(t *testing.T) {
	runTestCases(t, "conds", func(t *testing.T, c generatorCase) {
		out, err := generateWith(t, c.State, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestCondRejects checks each conditional rejection and its stated reason.
func TestCondRejects(t *testing.T) {
	runTestCases(t, "cond-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}
