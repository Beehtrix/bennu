// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package remote defines the component for the walk test.
// Its separate package prevents inlining into the page's table.
package remote

import "github.com/bilus/live-templ/live"

// Hand records the number of Inc calls in Count.
type Hand struct {
	Count int
}

func (h *Hand) Inc(lv live.Ctx) { h.Count++ }
