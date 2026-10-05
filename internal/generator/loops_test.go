// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import "testing"

// TestLoops checks the loop code the bennu CLI writes for each test case.
func TestLoops(t *testing.T) {
	runTestCases(t, "loops", func(t *testing.T, c generatorCase) {
		out, err := generateWith(t, c.State, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestLoopRejects checks that the bennu CLI rejects each loop with the test case's reason.
func TestLoopRejects(t *testing.T) {
	runTestCases(t, "loop-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}
