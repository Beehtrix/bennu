// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"sync"

	"github.com/bilus/live-templ/component"
)

// livePage is what a route renders with: its route pattern, how to build
// the page state, and how to turn that state into markup.
type livePage struct {
	// path is the registered pattern; the join re-derives path values
	// against it.
	path   string
	mount  func(Ctx) (any, error)
	pageFn func(state any) component.Component
}

// routes maps page paths to pages. The caller writes the path once, at
// registration, so a token stays valid for as long as the route does.
type routes struct {
	mu    sync.Mutex
	pages map[string]*livePage
}

func newRoutes() *routes {
	return &routes{pages: map[string]*livePage{}}
}

// add registers a page under path. It panics on an empty or duplicate path:
// both produce two pages that cannot be told apart, and registration is the
// last moment at which that is visible.
func (t *routes) add(path string, p *livePage) {
	if path == "" {
		panic("live: page path must not be empty")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, taken := t.pages[path]; taken {
		panic(fmt.Sprintf("live: page path %q registered twice", path))
	}
	t.pages[path] = p
}

func (t *routes) get(path string) (*livePage, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, ok := t.pages[path]
	return p, ok
}
