// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"context"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// TestNewRequiresATreeFunction checks that New rejects
// a nil tree function.
func TestNewRequiresATreeFunction(t *testing.T) {
	if _, err := component.New(nil); err == nil {
		t.Error("New accepted a nil tree function")
	}
}

// TestComponent checks the returned tree stitches to the expected markup.
func TestComponent(t *testing.T) {
	const markup = "<p>hi</p>"
	c, err := component.New(func(context.Context) (*tree.Tree, error) {
		return tree.New([]string{markup}), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	tr, err := c.RenderTree(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := string(tr.MarshalHTML()); got != markup {
		t.Fatalf("the tree stitches to %q, want %q", got, markup)
	}
}
