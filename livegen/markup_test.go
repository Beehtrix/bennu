// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/livegen"
	"github.com/bilus/live-templ/tree"
)

// TestMarkup checks that Markup returns a component's markup, or its error.
func TestMarkup(t *testing.T) {
	badge := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<i>3</i>")
		return err
	})
	got, err := livegen.Markup(t.Context(), badge)
	if err != nil {
		t.Fatal(err)
	}
	if got != tree.Raw("<i>3</i>") {
		t.Errorf("Markup gave %q, want <i>3</i>", got)
	}
	broken := templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("broken") })
	if _, err := livegen.Markup(t.Context(), broken); err == nil {
		t.Error("Markup hid the component's error")
	}
}
