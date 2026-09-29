// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package fixtures is the live package's test pages.
package fixtures

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// CtxProbe is a page state whose handler records the Ctx it received.
type CtxProbe struct{ saw chan string }

func NewCtxProbe(saw chan string) *CtxProbe { return &CtxProbe{saw: saw} }

// Right sends the house path value of the Ctx.
func (p *CtxProbe) Right(lv live.Ctx) { p.saw <- lv.PathValue("house") }

// ProbePage is the probe's component.
func ProbePage(lv live.Ctx, p *CtxProbe) live.Component {
	return component.Must(component.New(probePage(lv, p).Render, func(context.Context) (*tree.Tree, error) {
		return probePageTree(lv, p)
	}))
}

// Setter is a page state with one handler that takes a parameter.
type Setter struct {
	N   int
	set chan int
}

func NewSetter(set chan int) *Setter { return &Setter{set: set} }

// Set stores n and sends it on the channel.
func (s *Setter) Set(lv live.Ctx, n int) {
	s.N = n
	s.set <- n
}

// SetterPage is the setter's component.
func SetterPage(lv live.Ctx, s *Setter) live.Component {
	return component.Must(component.New(setterPage(lv, s).Render, func(context.Context) (*tree.Tree, error) {
		return setterPageTree(lv, s)
	}))
}

// Clicker is a page state that counts its handler's runs.
type Clicker struct {
	Pings   int
	clicked chan string
}

func NewClicker(clicked chan string) *Clicker { return &Clicker{clicked: clicked} }

// Ping counts the click and sends on the channel.
func (c *Clicker) Ping(lv live.Ctx) {
	c.Pings++
	c.clicked <- "Ping"
}

// ClickerPage is the clicker's component.
func ClickerPage(lv live.Ctx, c *Clicker) live.Component {
	return component.Must(component.New(clickerPage(lv, c).Render, func(context.Context) (*tree.Tree, error) {
		return clickerPageTree(lv, c)
	}))
}

// DevProbe is a page state that warns and panics on request.
type DevProbe struct{ Left int }

// NewDevProbe returns a probe with two items left.
func NewDevProbe() *DevProbe { return &DevProbe{Left: 2} }

// Warn warns about the items left.
func (p *DevProbe) Warn(lv live.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Boom panics.
func (p *DevProbe) Boom(lv live.Ctx) { panic("boom") }

// DevProbePage returns the probe's component.
func DevProbePage(lv live.Ctx, p *DevProbe) live.Component {
	return component.Must(component.New(devProbePage(lv, p).Render, func(context.Context) (*tree.Tree, error) {
		return devProbePageTree(lv, p)
	}))
}
