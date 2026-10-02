package main

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// page is a live page for the interpreter, like live's livePage.
type page[T any] struct {
	view  func(lv live.Ctx, state *T) live.Component
	mount func(lv live.Ctx) (*T, error)
}

// newPage creates a page from a view and a mount.
func newPage[T any](view func(live.Ctx, *T) live.Component, mount func(live.Ctx) (*T, error)) page[T] {
	return page[T]{view: view, mount: mount}
}

// Mount builds a fresh state.
func (p page[T]) Mount(lv interpreter.Ctx) (any, error) {
	return p.mount(lv)
}

// View renders the state's tree in a fresh templ context.
func (p page[T]) View(lv interpreter.Ctx, state any) (*tree.Tree, error) {
	s, ok := state.(*T)
	if !ok {
		return nil, fmt.Errorf("page: the state is %T, want %T", state, s)
	}
	lv = lv.WithContext(templ.InitializeContext(lv))
	return p.view(lv, s).RenderTree(lv)
}

// HandleEvent runs the event's entry in the root state's dispatch table.
func (p page[T]) HandleEvent(lv interpreter.Ctx, state any, e component.Event) (any, error) {
	d, ok := state.(interface{ DispatchTable() live.DispatchTable })
	if !ok {
		return state, fmt.Errorf("page: %T has no dispatch table", state)
	}
	handler, ok := d.DispatchTable()[e.Method.String()]
	if !ok {
		return state, fmt.Errorf("page: no handler for %s", e.Method)
	}
	return state, handler(lv, e)
}
