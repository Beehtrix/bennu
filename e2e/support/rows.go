// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// item is an item of the rows page: its id, title, owner and click count.
type item struct {
	ID     int
	Title  string
	Hidden bool
	Owner  *owner
	N      int
}

// owner names who owns an item.
type owner struct{ Name string }

// rows is the page state of /rows: the items, the limit of #first-n and the filter.
type rows struct {
	Items  []*item
	Limit  int
	Filter bool
}

func mountRows(live.Ctx) (*rows, error) {
	return &rows{
		Items: []*item{
			{ID: 1, Title: "a", Owner: &owner{Name: "ann"}},
			{ID: 2, Title: "b", Hidden: true},
			{ID: 3, Title: "c", Owner: &owner{Name: "cid"}},
		},
		Limit: 1,
	}, nil
}

// MoreLimit shows one more row in #first-n.
func (r *rows) MoreLimit(lv live.Ctx) { r.Limit++ }

func rowsComponent(lv live.Ctx, r *rows) live.Component {
	return component.Must(component.New(
		rowsPage(lv, r).Render,
		func(context.Context) (*tree.Tree, error) {
			return rowsPageTree(lv, r)
		},
	))
}
