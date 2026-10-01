// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package p

import (
	"context"

	"fixture/ui"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// C counts calls of Inc in N.
type C struct{ N int }

func (c *C) Inc(lv live.Ctx) { c.N++ }

// D counts calls of Dec in N.
type D struct{ N int }

func (d *D) Dec(lv live.Ctx) { d.N++ }

// O counts calls of Inc in N.
type O struct{ N int }

func (o *O) Inc(lv live.Ctx) { o.N++ }

// Pair holds a counter in the field Inner.
type Pair struct{ Inner C }

// InnerPtr returns the inner counter.
func (p *Pair) InnerPtr() *C { return &p.Inner }

// Base holds Inner, promoted into B, and counts calls of Clear in N.
type Base struct {
	Inner C
	N     int
}

// Clear counts its calls, and B gets it by promotion.
func (b *Base) Clear(lv live.Ctx) { b.N++ }

// B holds the page's state, with fields and methods for each state argument.
type B struct {
	N           int
	On          bool
	Key         string
	Left, Right C
	LP, RP      Pair
	Base
	C     C
	Down  D
	Far   O
	Items []C
	Grid  [][]C
	Ptr   *C
	M     map[string]*C
	UI    ui.Tally
	Duo   ui.Duo
}

// Save counts calls on the page's own state.
func (b *B) Save(lv live.Ctx) { b.N++ }

// Cell returns the left counter.
func (b *B) Cell() *C { return &b.Left }

// Other returns the right counter.
func (b *B) Other() *C { return &b.Right }

// Dee returns the counter of type D.
func (b *B) Dee() *D { return &b.Down }

// Pairs returns the left pair.
func (b *B) Pairs() *Pair { return &b.LP }

// NewB returns a page state with every counter at zero.
func NewB(on bool) *B {
	return &B{
		On:    on,
		Key:   "k",
		Items: make([]C, 2),
		Grid:  [][]C{make([]C, 2), make([]C, 2)},
		Ptr:   &C{},
		M:     map[string]*C{"k": {}},
	}
}

// PageComponent returns the page's component, built from page and pageTree.
func PageComponent(lv live.Ctx, b *B) live.Component {
	return component.Must(component.New(
		func(context.Context) (*tree.Tree, error) { return pageTree(lv, b) },
	))
}
