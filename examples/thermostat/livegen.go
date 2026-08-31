// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"strconv"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// TODO: hand-written until livegen arrives. livegen will emit this file
// from thermostat.templ, with the same statics.
func thermostatPageComponent(t *Thermostat) component.Component {
	return component.Must(component.New(
		thermostatPage(t).Render,
		func(ctx context.Context) (*tree.Tree, error) {
			return thermostatPageTree(ctx, t)
		},
	))
}

func thermostatPageTree(ctx context.Context, t *Thermostat) (*tree.Tree, error) {
	tr := tree.New([]string{
		`Current temperature: `,
		`°F <button phx-click="IncTemperature">+</button>`,
	})
	tr.Set(0, strconv.Itoa(t.Temperature))
	return tr, nil
}
