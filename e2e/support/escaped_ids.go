// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "github.com/bilus/bennu"

// escapedIDs is a page whose component ids need escapes or full paths.
type escapedIDs struct {
	Items   []*tick
	Section string
	Panel   tick
	Labels  []*tick
	Grid    []*gridRow
}

// gridRow is a row with two inner lists of ticks.
type gridRow struct {
	ID     int
	Cells  []*tick
	Others []*tick
}

// tick is a component's state, a counter.
type tick struct {
	ID   int
	Name string
	N    int
}

// Add counts a click.
func (t *tick) Add(lv bennu.Ctx) { t.N++ }

// mountEscapedIDs starts with items, a section name, labels and a grid row.
func mountEscapedIDs(bennu.Ctx) (*escapedIDs, error) {
	labels := []*tick{{Name: "a\rb"}, {Name: "a\nb"}, {Name: "x\x00y"}, {Name: "x\uFFFDy"}, {Name: "\xff"}, {Name: "\uFFFD"}}
	grid := []*gridRow{{ID: 1, Cells: []*tick{{ID: 7}}, Others: []*tick{{ID: 7}}}}
	return &escapedIDs{Items: []*tick{{ID: 1}, {ID: 2}, {ID: 3}}, Section: "world/europe", Labels: labels, Grid: grid}, nil
}
