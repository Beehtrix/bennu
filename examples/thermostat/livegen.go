// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

func thermostatPageComponent(t *Thermostat) live.Component {
	return live.MustComponent(live.NewComponent(
		thermostatPage(t).Render,
		func(ctx context.Context) (*tree.Tree, error) {
			return thermostatPageTree(ctx, t)
		},
	))
}
