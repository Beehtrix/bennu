// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/tree"
	"github.com/bilus/bennu/internal/wire"
	"github.com/bilus/bennu/livegen"
)

// View is a joined page: its state, a connected lv and the last render.
type View struct {
	lv    bennu.Ctx
	page  func(lv bennu.Ctx) (*livegen.Tree, error)
	state any // the page's state, for an event sent by its name
	last  *livegen.Tree
}

// NewView joins page for state, encoding a full render as a join's reply.
func NewView[T any](tb testing.TB, lv bennu.Ctx, page func(lv bennu.Ctx, state *T) (*livegen.Tree, error), state *T) *View {
	if err := checkLv(lv); err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
	if page == nil {
		tb.Helper()
		tb.Fatal("test: NewView has no page")
	}
	v := newView(livectx.Connect(lv), func(lv bennu.Ctx) (*livegen.Tree, error) { return page(lv, state) })
	v.state = state
	v.Join(tb)
	return v
}

// newView creates a view over a connected lv, before its first join.
func newView(lv bennu.Ctx, page func(lv bennu.Ctx) (*livegen.Tree, error)) *View {
	return &View{lv: lv, page: page}
}

// Join renders the state in full, encodes it as a join's reply, and keeps the tree.
func (v *View) Join(tb testing.TB) {
	if err := v.join(); err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
}

// join renders the state in full, encodes it as a join's reply, and keeps the tree.
func (v *View) join() error {
	t, err := v.render()
	if err == nil {
		_, err = wire.Rendered(t)
	}
	livectx.ResetWarnings(v.lv)
	if err != nil {
		return err
	}
	v.last = t
	return nil
}

// Event runs handler, renders, encodes the change, and reports whether the tree differs from the last.
func (v *View) Event(tb testing.TB, handler func(lv bennu.Ctx)) bool {
	if handler == nil {
		tb.Helper()
		tb.Fatal("test: Event has no handler")
	}
	handler(v.lv)
	changed, err := v.rerender()
	if err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
	return changed
}

// rerender renders after an event, encodes the change, keeps the tree, and reports whether it differs from the last.
func (v *View) rerender() (bool, error) {
	t, err := v.render()
	changed := false
	if err == nil {
		var c tree.Change
		c, changed = tree.Compare(v.last, t)
		_, err = wire.Diff(c)
	}
	livectx.ResetWarnings(v.lv)
	if err != nil {
		return false, err
	}
	v.last = t
	return changed, nil
}

// render renders the page over a fresh templ context, after clearing recorded components.
func (v *View) render() (*livegen.Tree, error) {
	livectx.ResetRender(v.lv)
	t, err := v.page(v.lv.WithContext(templ.InitializeContext(v.lv)))
	if err == nil {
		err = livectx.RenderError(v.lv)
	}
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	if t == nil {
		return nil, errors.New("render: the page returned no tree")
	}
	return t, nil
}
