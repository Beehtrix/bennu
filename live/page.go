// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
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
