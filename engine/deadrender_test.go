// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/engine"
)

// TestDeadRenderReturnsTheMainContainer checks that the engine dead-renders
// the hello view inside a container marked data-phx-main with the view's ID.
func TestDeadRenderReturnsTheMainContainer(t *testing.T) {
	body, err := newEngine().DeadRender(t.Context(), "/hello", &url.URL{Path: "/hello"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `<div id="` + engine.ViewID("/hello") + `" data-phx-main data-phx-session="`
	if !strings.HasPrefix(body, want) || !strings.HasSuffix(body, `"><p>hello</p></div>`) {
		t.Fatalf("DeadRender = %s, want the hello markup in its main container", body)
	}
}

// TestDeadRenderRejectsAnUnknownView checks that an unregistered view name
// produces an error.
func TestDeadRenderRejectsAnUnknownView(t *testing.T) {
	if _, err := newEngine().DeadRender(t.Context(), "/nowhere", &url.URL{Path: "/nowhere"}, nil); err == nil {
		t.Fatal("DeadRender rendered a view that nobody registered")
	}
}
