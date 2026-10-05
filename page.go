// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"net/http"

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
