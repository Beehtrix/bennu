// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

func thermostatPageComponent(lv live.Ctx, t *Thermostat) live.Component {
	return component.Must(component.New(
		thermostatPage(lv, t).Render,
		func(context.Context) (*tree.Tree, error) {
			return thermostatPageTree(lv, t)
		},
	))
}
