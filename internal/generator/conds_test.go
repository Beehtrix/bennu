// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import "testing"

// TestConds checks the generated conditional code against each case's expected fragment.
func TestConds(t *testing.T) {
	runTestCases(t, "conds", func(t *testing.T, c generatorCase) {
		checkGenerated(t, c, withoutDirectives(generateIn(t, stateDir(t, c.State), c.Template)))
	})
}

// TestCondRejects checks each conditional rejection and its stated reason.
func TestCondRejects(t *testing.T) {
	runTestCases(t, "cond-rejects", func(t *testing.T, c generatorCase) {
		checkRejected(t, c, rejectionIn(t, stateDir(t, c.State), c.Template))
	})
}
