// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// raw is a page state whose values reach a style and a script element.
type raw struct {
	Media string
	Count int
}

// Toggle switches the style between all media and none, and counts the switches.
func (r *raw) Toggle(lv live.Ctx) {
	if r.Media == "all" {
		r.Media = "not all"
	} else {
		r.Media = "all"
	}
	r.Count++
}

func mountRaw(live.Ctx) (*raw, error) {
	return &raw{Media: "all"}, nil
}

func rawComponent(lv live.Ctx, r *raw) live.Component {
	return component.Must(component.New(
		rawPage(lv, r).Render,
		func(context.Context) (*tree.Tree, error) {
			return rawPageTree(lv, r)
		},
	))
}
