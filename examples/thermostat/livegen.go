// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

func thermostatPageComponent(t *Thermostat) component.Component {
	return component.Must(component.New(
		thermostatPage(t).Render,
		func(ctx context.Context) (*tree.Tree, error) {
			return thermostatPageTree(ctx, t)
		},
	))
}
