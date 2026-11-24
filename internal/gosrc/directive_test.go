// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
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

// marked marks the text at a position in p.templ.
func marked(t *testing.T, text string, line, col int) string {
	t.Helper()
	m, err := gosrc.Marked(text, "p.templ", line, col)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestPlaceDirectives writes the directives of each marked excerpt into its line.
func TestPlaceDirectives(t *testing.T) {
	type testCase struct{ Description, Source, At, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/place-directives.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			before, rest, _ := strings.Cut(c.Source, "{{")
			excerpt, after, _ := strings.Cut(rest, "}}")
			line, col := lineCol(t, c.At)
			src := before + marked(t, excerpt, line, col) + after
			if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != c.Expected {
				t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, c.Expected)
			}
		})
	}
}

// TestPlaceDirectives_DirectivesBefore places two excerpts on one line.
func TestPlaceDirectives_DirectivesBefore(t *testing.T) {
	src := "g(" + marked(t, "x", 2, 3) + ", " + marked(t, "y", 2, 6) + ")"
	want := "g(/*line p.templ:2:3*/x/*line p_live.go:1:47*/,/*line p.templ:2:6*/y/*line p_live.go:1:92*/)"
	if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != want {
		t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, want)
	}
}

// TestPlaceDirectives_StringLiteral places nothing over a marker's text in a string.
func TestPlaceDirectives_StringLiteral(t *testing.T) {
	for _, src := range []string{`s := "/*@at "`, `s := "/*@at p.templ:1:1@*/"`, `s := "/*@back@*/"`} {
		if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != src {
			t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, src)
		}
	}
}

// TestMarked_StringLiteral marks an excerpt with a marker's text in a string.
func TestMarked_StringLiteral(t *testing.T) {
	src := "f(" + marked(t, `"/*@back@*/"`, 1, 3) + ")"
	want := `f(/*line p.templ:1:3*/"/*@back@*/"/*line p_live.go:1:58*/)`
	if got := string(gosrc.PlaceDirectives([]byte(src), "p_live.go")); got != want {
		t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, want)
	}
}

// TestPlaceDirectives_NestedExcerpts returns to the outer excerpt's place after an inner one.
func TestPlaceDirectives_NestedExcerpts(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{
			name: "an inner excerpt on the outer one's line",
			src:  "f(" + marked(t, "g("+marked(t, "x", 1, 5)+", y)", 1, 3) + ")",
			want: "f(/*line p.templ:1:3*/g(/*line p.templ:1:5*/x/*line p.templ:1:6*/, y)/*line p_live.go:1:93*/)",
		},
		{
			name: "an inner excerpt on a later line",
			src:  "f(" + marked(t, "g(\n"+marked(t, "x", 2, 1)+")", 1, 3) + ")",
			want: "f(/*line p.templ:1:3*/g(\n/*line p.templ:2:1*/x/*line p.templ:2:2*/)/*line p_live.go:2:66*/)",
		},
		{
			name: "an inner excerpt that ends the outer one",
			src:  "f(" + marked(t, "g("+marked(t, "x", 1, 5), 1, 3) + "))",
			want: "f(/*line p.templ:1:3*/g(/*line p.templ:1:5*/x/*line p.templ:1:6*//*line p_live.go:1:89*/))",
		},
		{
			name: "an excerpt inside an inner excerpt",
			src:  "f(" + marked(t, "g("+marked(t, "h("+marked(t, "x", 1, 7)+")", 1, 5)+")", 1, 3) + ")",
			want: "f(/*line p.templ:1:3*/g(/*line p.templ:1:5*/h(/*line p.templ:1:7*/x/*line p.templ:1:8*/)/*line p.templ:1:9*/)/*line p_live.go:1:134*/)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := string(gosrc.PlaceDirectives([]byte(c.src), "p_live.go")); got != c.want {
				t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// TestPlaceDirectives_BaseNames checks that both directives omit the directory.
func TestPlaceDirectives_BaseNames(t *testing.T) {
	m, err := gosrc.Marked("x", "sub/p.templ", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	src := "f(" + m + ")"
	want := "f(/*line p.templ:1:3*/x/*line p_live.go:1:47*/)"
	if got := string(gosrc.PlaceDirectives([]byte(src), "sub/p_live.go")); got != want {
		t.Errorf("PlaceDirectives wrote\n%s\nwant\n%s", got, want)
	}
}
