// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/tree"
)

// TestNewRequiresCompleteComponent ensures that a component is complete in that it
// knows how to render both HTML bytes and its tree.
func TestNewRequiresCompleteComponent(t *testing.T) {
	render := func(context.Context, io.Writer) error { return nil }
	build := func(context.Context) (*tree.Tree, error) { return tree.New([]string{""}), nil }

	if _, err := component.New(nil, build); err == nil {
		t.Error("New accepted a nil render function")
	}
	if _, err := component.New(render, nil); err == nil {
		t.Error("New accepted a nil tree function")
	}
}

// TestComponent checks the component itself renders and returns the tree.
func TestComponent(t *testing.T) {
	const markup = "<p>hi</p>"
	c, err := component.New(
		func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, markup)
			return err
		},
		func(context.Context) (*tree.Tree, error) {
			return tree.New([]string{markup}), nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	var b strings.Builder
	if err := c.RenderHTML(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	tr, err := c.RenderTree(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got, err := tr.MarshalHTML()
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(got) {
		t.Fatalf("render wrote %q, tree stitches to %q", b.String(), got)
	}
}
