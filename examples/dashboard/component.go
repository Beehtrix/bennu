// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

func dashboardComponent(lv live.Ctx, d *Dashboard) live.Component {
	return component.Must(component.New(
		dashboardPage(lv, d).Render,
		func(context.Context) (*tree.Tree, error) {
			return dashboardPageTree(lv, d)
		},
	))
}
