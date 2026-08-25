// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"context"
	"io"

	"github.com/bilus/live-templ/tree"
)

// Component is a renderable piece of UI.
type Component struct {
	render func(ctx context.Context, w io.Writer) error
	build  func(ctx context.Context) (*tree.Tree, error)
}

// New pairs a render function with the split behind the same markup. A nil
// build means the markup has no slots, and Tree then answers with one static.
func New(
	render func(ctx context.Context, w io.Writer) error,
	build func(ctx context.Context) (*tree.Tree, error),
) Component {
	return Component{render: render, build: build}
}

// Render streams the component's markup.
func (c Component) Render(ctx context.Context, w io.Writer) error {
	if c.render == nil {
		return nil
	}
	return c.render(ctx, w)
}

// Tree generates the render tree from the markup; the join payload sent over
// a WebSocket is built from it.
func (c Component) Tree(ctx context.Context) (*tree.Tree, error) {
	if c.build == nil {
		return tree.New([]string{""}), nil
	}
	return c.build(ctx)
}
