// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import "testing"

// TestGenerateAppliesTheTransforms checks that the tree of each test case has the transformed markup.
func TestGenerateAppliesTheTransforms(t *testing.T) {
	runTestCases(t, "transforms", func(t *testing.T, c generatorCase) {
		out, err := generate(t, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestSugarCompiles checks that the sugar fixture's generated files build.
func TestSugarCompiles(t *testing.T) {
	if out := compileFixture(t, "sugar"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}
