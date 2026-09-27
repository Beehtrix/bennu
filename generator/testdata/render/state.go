// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"github.com/a-h/templ"

	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"

	"fixture/ui"
)

// S is the state of every template of TestRenderMatchesTempl.
type S struct {
	Name, Markup, URL, Style, Media string
	Count                           int
	On                              bool
	Left, Right                     C
	UI                              ui.Tally
	Names                           []string
	Grid                            [][]int
	Cells                           []C
}

// Inc counts a click.
func (s *S) Inc(lv live.Ctx) { s.Count++ }

// Add adds n to the count.
func (s *S) Add(lv live.Ctx, n int) { s.Count += n }

// C is the state of a nested component.
type C struct{ N int }

// Inc counts a click.
func (c *C) Inc(lv live.Ctx) { c.N++ }

// States returns the zero state and a full one, for the probe.
func States() map[string]*S {
	return map[string]*S{
		"zero": {},
		"full": {
			Name: "Ann", Markup: `<b>&"'</b>`, URL: "javascript:alert(1)", Style: "color: red", Media: "print",
			Count: 3, On: true, Left: C{N: 1}, Right: C{N: 2}, UI: ui.Tally{N: 4},
			Names: []string{"x", "y", "z"}, Grid: [][]int{{1, 2}, {3}}, Cells: []C{{N: 1}, {N: 2}},
		},
	}
}

// Case is a template of TestRenderMatchesTempl: its templ component and its tree.
type Case struct {
	Render func(lv live.Ctx, s *S) templ.Component
	Tree   func(lv live.Ctx, s *S) (*tree.Tree, error)
}
