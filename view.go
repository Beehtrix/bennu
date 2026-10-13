// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/tree"
)

// view stores the callbacks and settings for a registered view.
type view struct {
	// name identifies the view in signed tokens. For pages, it is the route
	// pattern used to reconstruct path values during a join.
	name   string
	mount  func(Ctx) (any, error)
	render func(lv Ctx, state any) (*tree.Tree, error)
	// session is the WithSession read, or nil.
	session func(*http.Request) (map[string]string, error)
}

// newView creates a named view with render and mount callbacks.
func newView(name string, render func(lv Ctx, state any) (*tree.Tree, error), mount func(Ctx) (any, error)) *view {
	return &view{name: name, mount: mount, render: render}
}

// readSession calls the configured session reader for the HTTP request.
// It returns an empty map when the view has no reader.
func (v *view) readSession(r *http.Request) (map[string]string, error) {
	if v.session == nil {
		return map[string]string{}, nil
	}
	return v.session(r)
}

// Mount calls the view's mount function with the connected context.
func (v *view) Mount(lv Ctx) (any, error) {
	state, err := v.mount(lv)
	if err != nil {
		return nil, fmt.Errorf("mount: %w", err)
	}
	return state, nil
}

// Render builds the state's tree with a newly initialized templ context.
func (v *view) Render(lv Ctx, state any) (*tree.Tree, error) {
	lv = lv.WithContext(templ.InitializeContext(lv))
	return v.render(lv, state)
}

// HandleClientEvent dispatches the event to a handler on state and
// returns that state for rendering.
func (v *view) HandleClientEvent(lv Ctx, state any, e message.Event) (any, error) {
	return state, interpreter.Dispatch(lv, state, e)
}

// ServerEvent is a message from another view process on this connection.
type ServerEvent = message.ServerEvent

// serverEventHandler lets a view's state receive messages from other
// processes through HandleServerEvent.
type serverEventHandler interface {
	HandleServerEvent(lv Ctx, e ServerEvent)
}

// HandleServerEvent invokes the state's server event handler, if present,
// and returns the state for rendering.
func (v *view) HandleServerEvent(lv Ctx, state any, e ServerEvent) (any, error) {
	if h, ok := state.(serverEventHandler); ok {
		h.HandleServerEvent(lv, e)
	}
	return state, nil
}
