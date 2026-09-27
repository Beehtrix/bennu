// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/internal/testcases"
)

// lineCol reads a position written as line:col.
func lineCol(t *testing.T, at string) (int, int) {
	t.Helper()
	var line, col int
	if _, err := fmt.Sscanf(at, "%d:%d", &line, &col); err != nil {
		t.Fatal(err)
	}
	return line, col
}

// TestPlaceDirectives writes the directives of each marked excerpt into its line.
func TestPlaceDirectives(t *testing.T) {
	type testCase struct{ Description, Source, At, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/place-directives.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			before, rest, _ := strings.Cut(c.Source, "{{")
			excerpt, after, _ := strings.Cut(rest, "}}")
			line, col := lineCol(t, c.At)
			src := before + gosrc.Marked(excerpt, "p.templ", line, col) + after
			if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != c.Expected {
				t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, c.Expected)
			}
		})
	}
}

// TestPlaceDirectivesCountsTheDirectivesBefore places two excerpts on one line.
func TestPlaceDirectivesCountsTheDirectivesBefore(t *testing.T) {
	src := "g(" + gosrc.Marked("x", "p.templ", 2, 3) + ", " + gosrc.Marked("y", "p.templ", 2, 6) + ")"
	want := "g(/*line p.templ:2:3*/x/*line p_live.go:1:47*/,/*line p.templ:2:6*/y/*line p_live.go:1:92*/)"
	if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != want {
		t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, want)
	}
}

// TestMarkedRejectsANestedMarker checks the panic on an excerpt that holds a marker.
func TestMarkedRejectsANestedMarker(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("an excerpt with a marker inside was accepted")
		}
	}()
	inner := gosrc.Marked("x", "p.templ", 1, 1)
	gosrc.Marked(inner, "p.templ", 1, 1)
}
