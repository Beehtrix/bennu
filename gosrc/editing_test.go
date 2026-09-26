// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"strconv"
	"testing"

	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/internal/testcases"
)

func TestEditCallArg(t *testing.T) {
	type testCase struct{ Description, Expr, Arg, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/edit-call-arg.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			i, err := strconv.Atoi(c.Arg)
			if err != nil {
				t.Fatal(err)
			}
			got := gosrc.EditCallArg(c.Expr, i, func(call gosrc.Call, arg string) string {
				return "<" + call.Fun + ":" + arg + ">"
			})
			if got != c.Expected {
				t.Errorf("EditCallArg(%s, %d) = %s, want %s", c.Expr, i, got, c.Expected)
			}
		})
	}
}
