// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package p

import (
	"context"
	"io"

	"fixture/ui"

	"github.com/a-h/templ"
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

// B holds the page's state, with fields and methods for the table's state arguments.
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
	Hand  H
	HP    HP
	UI    ui.Tally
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
		page(lv, b).Render,
		func(context.Context) (*tree.Tree, error) { return pageTree(lv, b) },
	))
}

// H holds the count of a component written in Go.
type H struct{ N int }

func (h *H) Inc(lv live.Ctx) { h.N++ }

// DispatchTable maps H's one event name to Inc.
func (h *H) DispatchTable() live.DispatchTable {
	return live.DispatchTable{"H:Inc": func(lv live.Ctx, _ live.Event) error {
		h.Inc(lv)
		return nil
	}}
}

// handTree renders H's button with its event name.
func handTree(lv live.Ctx, h *H) (*tree.Tree, error) {
	t := tree.New([]string{`<b phx-click="`, `">h</b>`})
	t.Set(0, tree.Text(live.On(lv, h.Inc)))
	return t, nil
}

// hand renders H's markup for the dead render.
func hand(lv live.Ctx, h *H) templ.Component { return markup(handTree(lv, h)) }

// HP holds a counter for cell under the id Inner, in a Go component.
type HP struct{ Inner C }

// DispatchTarget returns the counter for the id Inner.
func (hp *HP) DispatchTarget(id string) (any, bool) {
	if id == "Inner" {
		return &hp.Inner, true
	}
	return nil, false
}

// handPairTree nests the generated cell's tree under the id Inner.
func handPairTree(lv live.Ctx, hp *HP) (*tree.Tree, error) {
	inner, err := cellTree(lv.WithID("Inner"), &hp.Inner)
	if err != nil {
		return nil, err
	}
	t := tree.New([]string{"<div>", "</div>"})
	t.Set(0, inner)
	return t, nil
}

// handPair renders HP's markup for the dead render.
func handPair(lv live.Ctx, hp *HP) templ.Component { return markup(handPairTree(lv, hp)) }

// markup renders a tree's markup, or fails with the tree's error.
func markup(t *tree.Tree, err error) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if err != nil {
			return err
		}
		_, werr := w.Write(t.MarshalHTML())
		return werr
	})
}
