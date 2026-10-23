// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package srcmatch_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/srcmatch"
	"github.com/bilus/bennu/internal/testcases"
)

// TestMatch checks that the source of each test case matches its pattern with the wanted bindings.
func TestMatch(t *testing.T) {
	type testCase struct{ Name, Pattern, Source, Bindings string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/match.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			bound, err := srcmatch.Match(c.Pattern, c.Source)
			if err != nil {
				t.Fatal(err)
			}
			if got := bindingsText(bound); got != c.Bindings {
				t.Errorf("bound %q, want %q", got, c.Bindings)
			}
		})
	}
}

// bindingsText writes the bindings as $1=a $2=b, in the metavariables' order.
func bindingsText(bound map[string]string) string {
	var list []string
	for name, id := range bound {
		list = append(list, name+"="+id)
	}
	slices.Sort(list)
	return strings.Join(list, " ")
}

// TestMatchRejects checks that the source of each test case fails with the expected error.
func TestMatchRejects(t *testing.T) {
	type testCase struct{ Name, Pattern, Source, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/match-rejects.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			_, err := srcmatch.Match(c.Pattern, c.Source)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("Match answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
