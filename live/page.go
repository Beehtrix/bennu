// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import "net/http"

// livePage is a live page as Handler registered it.
type livePage struct {
	// path is the registered pattern; the join re-derives path values
	// against it.
	path  string
	mount func(Ctx) (any, error)
	view  func(lv Ctx, state any) Component
	// session is the WithSession read, or nil.
	session func(*http.Request) (map[string]string, error)
}

// newLivePage returns the live page at the path with its view and mount.
func newLivePage(path string, view func(lv Ctx, state any) Component, mount func(Ctx) (any, error)) *livePage {
	return &livePage{path: path, mount: mount, view: view}
}

// readSession runs the WithSession read over the dead render's request.
// A page without one has an empty session.
func (p *livePage) readSession(r *http.Request) (map[string]string, error) {
	if p.session == nil {
		return map[string]string{}, nil
	}
	return p.session(r)
}
