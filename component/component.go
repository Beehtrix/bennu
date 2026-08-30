// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"context"
	"errors"
	"io"

	"github.com/bilus/live-templ/tree"
)

// Component is a renderable piece of UI.
type Component struct {
	render func(ctx context.Context, w io.Writer) error
	tree   func(ctx context.Context) (*tree.Tree, error)
}

// New pairs a render function with the split behind the same markup. The
// split is required: without one, a component cannot serve a join.
func New(
	render func(ctx context.Context, w io.Writer) error,
	tree func(ctx context.Context) (*tree.Tree, error),
) (Component, error) {
	if render == nil {
		return Component{}, errors.New("component: render must not be nil")
	}
	if tree == nil {
		return Component{}, errors.New("component: tree must not be nil")
	}
	return Component{render: render, tree: tree}, nil
}

// Must returns the component, or panics when New refused it. Pairing
// functions use it because their signature has no room for an error.
func Must(c Component, err error) Component {
	if err != nil {
		panic(err)
	}
	return c
}

// Render streams the component's markup.
func (c Component) Render(ctx context.Context, w io.Writer) error {
	return c.render(ctx, w)
}

// Tree generates the render tree from the markup; the join payload sent over
// a WebSocket is built from it.
func (c Component) Tree(ctx context.Context) (*tree.Tree, error) {
	if c.tree == nil {
		return nil, errors.New("component: no tree")
	}
	return c.tree(ctx)
}
