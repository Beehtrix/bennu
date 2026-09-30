// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"context"
	"errors"

	"github.com/bilus/live-templ/tree"
)

// Component holds the function that builds
// its render tree.
type Component struct {
	renderTree func(ctx context.Context) (*tree.Tree, error)
}

// New builds a Component, returning an error for a nil tree function.
func New(renderTree func(ctx context.Context) (*tree.Tree, error)) (Component, error) {
	if renderTree == nil {
		return Component{}, errors.New("component: New: renderTree must not be nil")
	}
	return Component{renderTree: renderTree}, nil
}

// Must returns New's component, and panics on its error.
func Must(c Component, err error) Component {
	if err != nil {
		panic(err)
	}
	return c
}

// RenderTree generates the render tree from the markup; the join
// payload sent over a WebSocket is built from it.
func (c Component) RenderTree(ctx context.Context) (*tree.Tree, error) {
	return c.renderTree(ctx)
}
