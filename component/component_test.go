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

// TestNewRefusesAComponentWithNoSplit is what makes the nil impossible to reach
// later: without it, a component that cannot report its split would fail at join
// time instead of at construction.
func TestNewRefusesAComponentWithNoSplit(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New accepted a nil tree function")
		}
	}()
	component.New(func(context.Context, io.Writer) error { return nil }, nil)
}

// TestZeroComponentReportsItHasNoTree covers the one value New cannot police: a
// caller can still write component.Component{}, and Tree has to answer with an
// error rather than dereference nil.
func TestZeroComponentReportsItHasNoTree(t *testing.T) {
	var c component.Component
	if _, err := c.Tree(context.Background()); err == nil {
		t.Fatal("the zero Component returned a tree")
	}
}

// TestRenderWithoutARenderFunctionWritesNothing pairs with it: Render is the
// half that stays quiet rather than failing, and the asymmetry is deliberate.
func TestRenderWithoutARenderFunctionWritesNothing(t *testing.T) {
	var c component.Component
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	if b.String() != "" {
		t.Fatalf("wrote %q", b.String())
	}
}

// TestNewPairsRenderWithItsSplit checks the pairing itself, which is all this type
// does: New keeps both functions and hands each one back through its own method.
func TestNewPairsRenderWithItsSplit(t *testing.T) {
	const markup = "<p>hi</p>"
	c := component.New(
		func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, markup)
			return err
		},
		func(context.Context) (*tree.Tree, error) {
			return tree.New([]string{markup}), nil
		},
	)

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	tr, err := c.Tree(context.Background())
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
