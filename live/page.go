// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "net/http"

// view is a view as Handler or WithDevTools registered it.
type view struct {
	// name identifies the view in its tokens. A page's is its route's
	// pattern, and the join re-derives path values against it.
	name   string
	mount  func(Ctx) (any, error)
	render func(lv Ctx, state any) Component
	// session is the WithSession read, or nil.
	session func(*http.Request) (map[string]string, error)
}

// newView returns the view with the name, its render and its mount.
func newView(name string, render func(lv Ctx, state any) Component, mount func(Ctx) (any, error)) *view {
	return &view{name: name, mount: mount, render: render}
}

// readSession runs the WithSession read over the dead render's request.
// A page without one has an empty session.
func (v *view) readSession(r *http.Request) (map[string]string, error) {
	if v.session == nil {
		return map[string]string{}, nil
	}
	return v.session(r)
}
