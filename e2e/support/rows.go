// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"slices"

	"github.com/bilus/bennu"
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
func (it *item) Bump(lv bennu.Ctx) { it.N++ }

// Add increases the item's count by n.
func (it *item) Add(lv bennu.Ctx, n int) { it.N += n }

// owner names who owns an item.
type owner struct {
	Name string
	Rank int
}

// Promote increments the owner's rank.
func (o *owner) Promote(lv bennu.Ctx) { o.Rank++ }

// panel is the state of the nested component #panel, with items of its own.
type panel struct{ Items []*item }

// rows is the page state of /rows.
type rows struct {
	Items  []*item
	Owned  []*item // the items again, under a key of their own
	Panel  panel
	Stats  stats
	Limit  int
	Filter bool
}

// stats holds the page field's independent hit count.
type stats struct{ Hits int }

// Hit increments the field's hit count.
func (s *stats) Hit(lv bennu.Ctx) { s.Hits++ }

func mountRows(bennu.Ctx) (*rows, error) {
	items := []*item{
		{ID: 1, Title: "a", Owner: &owner{Name: "ann"}},
		{ID: 2, Title: "b", Hidden: true},
		{ID: 3, Title: "c", Owner: &owner{Name: "cid"}},
	}
	return &rows{
		Items: items,
		Owned: items,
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
func (r *rows) MoreLimit(lv bennu.Ctx) { r.Limit++ }

// Reverse reverses the items.
func (r *rows) Reverse(lv bennu.Ctx) { slices.Reverse(r.Items) }

// RemoveLast drops the last item.
func (r *rows) RemoveLast(lv bennu.Ctx) {
	if len(r.Items) > 0 {
		r.Items = r.Items[:len(r.Items)-1]
	}
}

// ToggleFilter hides or shows the hidden items in #first.
func (r *rows) ToggleFilter(lv bennu.Ctx) { r.Filter = !r.Filter }
