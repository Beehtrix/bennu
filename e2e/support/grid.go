// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"slices"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// gcell is a cell of the grid page: an id and a count.
type gcell struct{ ID, N int }

// Inc counts a click on the cell's own button.
func (c *gcell) Inc(lv live.Ctx) { c.N++ }

// grow is a row of the grid page: an id and its cells.
type grow struct {
	ID    int
	Cells []*gcell
}

// grid is the page state of /grid: the rows, and the count of ids given out.
type grid struct {
	Rows []*grow
	IDs  int
}

func newGrid(rows, cols int) *grid {
	g := &grid{}
	for range rows {
		g.addRow(cols)
	}
	return g
}

// id gives out the next id.
func (g *grid) id() int {
	g.IDs++
	return g.IDs
}

// addRow appends a row of cols cells.
func (g *grid) addRow(cols int) {
	row := &grow{ID: g.id()}
	for range cols {
		row.Cells = append(row.Cells, &gcell{ID: g.id()})
	}
	g.Rows = append(g.Rows, row)
}

func mountGrid(live.Ctx) (*grid, error) { return newGrid(2, 2), nil }

// AddRow appends a row as wide as the first.
func (g *grid) AddRow(lv live.Ctx) { g.addRow(len(g.Rows[0].Cells)) }

// AddCol appends a cell to every row.
func (g *grid) AddCol(lv live.Ctx) {
	for _, row := range g.Rows {
		row.Cells = append(row.Cells, &gcell{ID: g.id()})
	}
}

// Bump counts a click on the second cell of the first row.
func (g *grid) Bump(lv live.Ctx) { g.Rows[0].Cells[1].N++ }

// ReverseRows reverses the rows.
func (g *grid) ReverseRows(lv live.Ctx) { slices.Reverse(g.Rows) }

func gridComponent(lv live.Ctx, g *grid) live.Component {
	return component.Must(component.New(
		gridPage(lv, g).Render,
		func(context.Context) (*tree.Tree, error) {
			return gridPageTree(lv, g)
		},
	))
}
