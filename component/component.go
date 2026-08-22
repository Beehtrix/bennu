// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"context"
	"io"
)

// Component is a renderable piece of UI.
type Component struct {
	render func(ctx context.Context, w io.Writer) error
}

// New wraps a render function.
func New(render func(ctx context.Context, w io.Writer) error) Component {
	return Component{render: render}
}

// Render streams the component's markup.
func (c Component) Render(ctx context.Context, w io.Writer) error {
	if c.render == nil {
		return nil
	}
	return c.render(ctx, w)
}
