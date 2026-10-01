// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/engine"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/tree"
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

// crasher supplies a view whose Mount panics.
type crasher struct{ hello }

func (crasher) Mount(interpreter.Ctx) (any, error) { panic("boom") }

// crashPanel renders the latest crash message, as devtools does.
type crashPanel struct{ hello }

func (crashPanel) Mount(interpreter.Ctx) (any, error) { return "", nil }

func (crashPanel) HandleServerEvent(_ interpreter.Ctx, state any, e interpreter.ServerEvent) (any, error) {
	if down, ok := e.Payload.(interpreter.Down); ok && down.Crash != nil {
		return down.Crash.Message, nil
	}
	return state, nil
}

func (crashPanel) Render(_ interpreter.Ctx, state any) (*tree.Tree, error) {
	t := tree.New([]string{"<b>", "</b>"})
	t.Set(0, tree.Text(state.(string)))
	return t, nil
}

func TestDeadRenderShowsACrashInDevtools(t *testing.T) {
	e := newEngine()
	e.RegisterView("/crash", crasher{})
	e.RegisterDevTools("devtools", crashPanel{})
	body, err := e.DeadRender(t.Context(), "/crash", &url.URL{Path: "/crash"}, nil)
	if err == nil || !strings.Contains(body, "<b>panic: boom</b>") || !strings.Contains(body, "data-phx-main") ||
		!strings.HasSuffix(body, `"></div>`) {
		t.Fatalf("DeadRender = %s, %v, want devtools with the crash and an empty main container", body, err)
	}
}

// failing supplies a view whose Mount returns an error.
type failing struct{ hello }

func (failing) Mount(interpreter.Ctx) (any, error) { return nil, errors.New("db down") }

func TestDeadRenderFailsWithoutDevtools(t *testing.T) {
	e := newEngine()
	e.RegisterView("/fail", failing{})
	if body, err := e.DeadRender(t.Context(), "/fail", &url.URL{Path: "/fail"}, nil); body != "" || err == nil {
		t.Fatalf("DeadRender = %q, %v, want no body and an error", body, err)
	}
}
