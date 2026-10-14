// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package fixtures provides test pages for Bennu.
package fixtures

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/tree"
)

// CtxProbe holds page state for a handler that reports a value from its Bennu context.
type CtxProbe struct{ saw chan string }

func NewCtxProbe(saw chan string) *CtxProbe { return &CtxProbe{saw: saw} }

// Right sends the "house" path value from lv on the probe's channel.
func (p *CtxProbe) Right(lv bennu.Ctx) { p.saw <- lv.PathValue("house") }

// ProbePage makes the CtxProbe page's tree function available to tests.
func ProbePage(lv bennu.Ctx, p *CtxProbe) (*tree.Tree, error) { return probePageTree(lv, p) }

// Setter holds page state with a single handler that accepts an integer parameter.
type Setter struct {
	N   int
	set chan int
}

func NewSetter(set chan int) *Setter { return &Setter{set: set} }

// Set stores n in N and sends it on the setter's channel.
func (s *Setter) Set(lv bennu.Ctx, n int) {
	s.N = n
	s.set <- n
}

// SetterPage makes the Setter page's tree function available to tests.
func SetterPage(lv bennu.Ctx, s *Setter) (*tree.Tree, error) { return setterPageTree(lv, s) }

// Clicker holds page state and counts calls to its Ping handler.
type Clicker struct {
	Pings   int
	clicked chan string
}

func NewClicker(clicked chan string) *Clicker { return &Clicker{clicked: clicked} }

// Ping increments Pings and sends "Ping" on the clicker's channel.
func (c *Clicker) Ping(lv bennu.Ctx) {
	c.Pings++
	c.clicked <- "Ping"
}

// ClickerPage makes the Clicker page's tree function available to tests.
func ClickerPage(lv bennu.Ctx, c *Clicker) (*tree.Tree, error) { return clickerPageTree(lv, c) }

// DevProbe supplies warning and panic handlers for development tests.
type DevProbe struct{ Left int }

// NewDevProbe creates a probe with two items remaining.
func NewDevProbe() *DevProbe { return &DevProbe{Left: 2} }

// Warn records a low-stock warning with the remaining item count.
func (p *DevProbe) Warn(lv bennu.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Boom panics with the test value "boom".
func (p *DevProbe) Boom(lv bennu.Ctx) { panic("boom") }

// DevProbePage makes the DevProbe page's tree function available to tests.
func DevProbePage(lv bennu.Ctx, p *DevProbe) (*tree.Tree, error) { return devProbePageTree(lv, p) }
