// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// devProbe provides warning and panic handlers for the test page.
type devProbe struct{ Left int }

// Warn records a low-stock warning with the remaining item count.
func (p *devProbe) Warn(lv live.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Boom panics with the test value "boom".
func (p *devProbe) Boom(lv live.Ctx) { panic("boom") }

func devProbeComponent(lv live.Ctx, p *devProbe) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) { return devProbePageTree(lv, p) },
	))
}

// mountDevProbe records a mount warning and creates a probe with two items.
func mountDevProbe(lv live.Ctx) (*devProbe, error) {
	lv.Warn("mounted")
	return &devProbe{Left: 2}, nil
}

// mountDevCrash crashes the page's dead render with a "mount boom" panic.
func mountDevCrash(lv live.Ctx) (*devProbe, error) { panic("mount boom") }

// mountDevJoinCrash panics with "connected mount boom" once connected, so
// only the page's join crashes.
func mountDevJoinCrash(lv live.Ctx) (*devProbe, error) {
	if lv.Connected() {
		panic("connected mount boom")
	}
	return &devProbe{Left: 2}, nil
}
