// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "net/http"

// livePage is what a route renders with: its route pattern, how to build
// the page state, how to turn that state into markup, and what to keep
// in the session.
type livePage struct {
	// path is the registered pattern; the join re-derives path values
	// against it.
	path  string
	mount func(Ctx) (any, error)
	view  func(lv Ctx, state any) Component
	// session is the WithSession read, or nil.
	session func(*http.Request) (map[string]string, error)
}

// readSession runs the WithSession read over the dead render's request.
// A page without one has an empty session.
func (p *livePage) readSession(r *http.Request) (map[string]string, error) {
	if p.session == nil {
		return map[string]string{}, nil
	}
	return p.session(r)
}
