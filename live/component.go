// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"errors"
	"io"

	"github.com/bilus/live-templ/tree"
)

// Component is a renderable piece of UI.
type Component struct {
	renderHTML func(ctx context.Context, w io.Writer) error
	renderTree func(ctx context.Context) (*tree.Tree, error)
}

// NewComponent builds a Component from its two rendering functions. Both are
// required: a component without a tree cannot serve a join.
func NewComponent(
	renderHTML func(ctx context.Context, w io.Writer) error,
	renderTree func(ctx context.Context) (*tree.Tree, error),
) (Component, error) {
	if renderHTML == nil {
		return Component{}, errors.New("live: NewComponent: renderHTML must not be nil")
	}
	if renderTree == nil {
		return Component{}, errors.New("live: NewComponent: renderTree must not be nil")
	}
	return Component{renderHTML: renderHTML, renderTree: renderTree}, nil
}

// MustComponent returns the component, or panics when NewComponent refused it. Page
// functions use it because their signature has no room for an error.
func MustComponent(c Component, err error) Component {
	if err != nil {
		panic(err)
	}
	return c
}

// RenderHTML streams the component's markup.
func (c Component) RenderHTML(ctx context.Context, w io.Writer) error {
	return c.renderHTML(ctx, w)
}

// RenderTree generates the render tree from the markup; the join payload
// sent over a WebSocket is built from it.
func (c Component) RenderTree(ctx context.Context) (*tree.Tree, error) {
	if c.renderTree == nil {
		return nil, errors.New("component: no tree")
	}
	return c.renderTree(ctx)
}
