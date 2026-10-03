// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package remote holds the walk test's component, recorded by its own generated file.
package remote

import "github.com/bilus/live-templ/live"

// Hand records the number of Inc calls in Count.
type Hand struct {
	Count int
}

func (h *Hand) Inc(lv live.Ctx) { h.Count++ }
