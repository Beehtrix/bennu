// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// devProbe is a page state that warns and panics on request.
type devProbe struct{ Left int }

// Warn warns about the items left.
func (p *devProbe) Warn(lv live.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Boom panics.
func (p *devProbe) Boom(lv live.Ctx) { panic("boom") }

func devProbeComponent(lv live.Ctx, p *devProbe) live.Component {
	return component.Must(component.New(
		devProbePage(lv, p).Render,
		func(context.Context) (*tree.Tree, error) { return devProbePageTree(lv, p) },
	))
}

// mountDevProbe warns on every mount, so a page starts with one warning.
func mountDevProbe(lv live.Ctx) (*devProbe, error) {
	lv.Warn("mounted")
	return &devProbe{Left: 2}, nil
}
