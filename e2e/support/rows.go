// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"slices"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// item is an item of the rows page, with a counter of its own.
type item struct {
	ID      int
	Title   string
	Hidden  bool
	Owner   *owner
	Counter counter
	N       int
}

// Bump increments the item's count.
func (it *item) Bump(lv live.Ctx) { it.N++ }

// Add increases the item's count by n.
func (it *item) Add(lv live.Ctx, n int) { it.N += n }

// owner names who owns an item.
type owner struct {
	Name string
	Rank int
}

// Promote increments the owner's rank.
func (o *owner) Promote(lv live.Ctx) { o.Rank++ }

// panel is the state of the nested component #panel, with items of its own.
type panel struct{ Items []*item }

// rows is the page state of /rows.
type rows struct {
	Items  []*item
	Panel  panel
	Stats  stats
	Limit  int
	Filter bool
}

// stats holds the page field's independent hit count.
type stats struct{ Hits int }

// Hit increments the field's hit count.
func (s *stats) Hit(lv live.Ctx) { s.Hits++ }

func mountRows(live.Ctx) (*rows, error) {
	return &rows{
		Items: []*item{
			{ID: 1, Title: "a", Owner: &owner{Name: "ann"}},
			{ID: 2, Title: "b", Hidden: true},
			{ID: 3, Title: "c", Owner: &owner{Name: "cid"}},
		},
		Panel: panel{Items: []*item{{ID: 1, Title: "p"}}},
		Limit: 1,
	}, nil
}

// Visible returns the items that are not hidden.
func (r *rows) Visible() []*item {
	var visible []*item
	for _, it := range r.Items {
		if !it.Hidden {
			visible = append(visible, it)
		}
	}
	return visible
}

// MoreLimit shows one more row in #first-n.
func (r *rows) MoreLimit(lv live.Ctx) { r.Limit++ }

// Reverse reverses the items.
func (r *rows) Reverse(lv live.Ctx) { slices.Reverse(r.Items) }

// RemoveLast drops the last item.
func (r *rows) RemoveLast(lv live.Ctx) {
	if len(r.Items) > 0 {
		r.Items = r.Items[:len(r.Items)-1]
	}
}

// ToggleFilter hides or shows the hidden items in #first.
func (r *rows) ToggleFilter(lv live.Ctx) { r.Filter = !r.Filter }

func rowsComponent(lv live.Ctx, r *rows) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) {
			return rowsPageTree(lv, r)
		},
	))
}
