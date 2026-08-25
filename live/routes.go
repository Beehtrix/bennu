// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"sync"

	"github.com/bilus/live-templ/component"
)

// livePage is what a route renders with: how to build the page state, and
// how to turn that state into markup.
type livePage struct {
	mount  func(Ctx) (any, error)
	pageFn func(state any) component.Component
}

// routes maps page ids to pages. The caller chooses an id, so a name means
// the same page across builds and a token stays valid across a deploy.
type routes struct {
	mu    sync.Mutex
	pages map[string]*livePage
}

func newRoutes() *routes {
	return &routes{pages: map[string]*livePage{}}
}

// add registers a page under id. It panics on an empty or duplicate id:
// both produce two pages that cannot be told apart, and registration is the
// last moment at which that is visible.
func (t *routes) add(id string, p *livePage) {
	if id == "" {
		panic("live: page id must not be empty")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, taken := t.pages[id]; taken {
		panic(fmt.Sprintf("live: page id %q registered twice", id))
	}
	t.pages[id] = p
}

func (t *routes) get(id string) (*livePage, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, ok := t.pages[id]
	return p, ok
}
