// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package fixtures is the bennu package's test pages.
package fixtures

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/tree"
)

// CtxProbe is a page state whose handler records the Ctx it received.
type CtxProbe struct{ saw chan string }

func NewCtxProbe(saw chan string) *CtxProbe { return &CtxProbe{saw: saw} }

// Right sends the house path value of the Ctx.
func (p *CtxProbe) Right(lv bennu.Ctx) { p.saw <- lv.PathValue("house") }

// ProbePage exports the CtxProbe page's tree function for the tests.
func ProbePage(lv bennu.Ctx, p *CtxProbe) (*tree.Tree, error) { return probePageTree(lv, p) }

// Setter is a page state with one handler that takes a parameter.
type Setter struct {
	N   int
	set chan int
}

func NewSetter(set chan int) *Setter { return &Setter{set: set} }

// Set stores n and sends it on the channel.
func (s *Setter) Set(lv bennu.Ctx, n int) {
	s.N = n
	s.set <- n
}

// SetterPage exports the Setter page's tree function for the tests.
func SetterPage(lv bennu.Ctx, s *Setter) (*tree.Tree, error) { return setterPageTree(lv, s) }

// Clicker is a page state that counts its handler's runs.
type Clicker struct {
	Pings   int
	clicked chan string
}

func NewClicker(clicked chan string) *Clicker { return &Clicker{clicked: clicked} }

// Ping counts the click and sends on the channel.
func (c *Clicker) Ping(lv bennu.Ctx) {
	c.Pings++
	c.clicked <- "Ping"
}

// ClickerPage exports the Clicker page's tree function for the tests.
func ClickerPage(lv bennu.Ctx, c *Clicker) (*tree.Tree, error) { return clickerPageTree(lv, c) }

// DevProbe supplies warning and panic handlers for development tests.
type DevProbe struct{ Left int }

// NewDevProbe creates a probe whose remaining item count is two.
func NewDevProbe() *DevProbe { return &DevProbe{Left: 2} }

// Warn records a low-stock warning with the remaining item count.
func (p *DevProbe) Warn(lv bennu.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Boom panics with the test value "boom".
func (p *DevProbe) Boom(lv bennu.Ctx) { panic("boom") }

// DevProbePage exports the DevProbe page's tree function for the tests.
func DevProbePage(lv bennu.Ctx, p *DevProbe) (*tree.Tree, error) { return devProbePageTree(lv, p) }
