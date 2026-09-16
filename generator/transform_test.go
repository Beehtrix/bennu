// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import "testing"

// TestGenerateAppliesTheTransforms checks that each row's tree has the transformed markup.
func TestGenerateAppliesTheTransforms(t *testing.T) {
	runScenarios(t, "transforms", func(t *testing.T, c scenario) {
		out, err := livegen(t, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}
