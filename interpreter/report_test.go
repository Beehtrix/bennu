// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/tree"
)

// panicPage supplies a client event handler that panics for the test.
type panicPage struct{ Left int }

func (p *panicPage) Mount(interpreter.Ctx) (any, error) { return p, nil }

func (p *panicPage) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *panicPage) HandleClientEvent(interpreter.Ctx, any, component.Event) (any, error) {
	panic("boom")
}

func (p *panicPage) HandleServerEvent(_ interpreter.Ctx, state any, _ interpreter.ServerEvent) (any, error) {
	return state, nil
}

// TestCrashReportDescribesAPanic checks the event, state, error and application stack frame.
func TestCrashReportDescribesAPanic(t *testing.T) {
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	method, err := component.ParseMethod("panicPage:Boom")
	if err != nil {
		t.Fatal(err)
	}
	effects, _ := s.Handle(interpreter.NewClientEvent(component.NewEvent(method, map[string]string{"id": "7"})))
	c, ok := effects[0].(interpreter.Crash)
	if !ok {
		t.Fatalf("the event replied %#v, want a crash", effects)
	}
	r := c.Report
	if r.Phase != interpreter.PhaseClientEvent || r.Event != "panicPage:Boom" || r.Values["id"] != "7" ||
		r.Message != "panic: boom" || !strings.Contains(r.State, "Left:2") {
		t.Fatalf("the report is %+v", r)
	}
	var app bool
	for _, f := range r.Frames {
		app = app || (!f.Library && strings.HasSuffix(f.File, "report_test.go"))
	}
	if !app {
		t.Fatalf("no app frame in this file: %+v", r.Frames)
	}
}

// renderPanicPage mounts successfully and panics during Render.
type renderPanicPage struct{ Left int }

func (p *renderPanicPage) Mount(interpreter.Ctx) (any, error) { return p, nil }

func (p *renderPanicPage) Render(interpreter.Ctx, any) (*tree.Tree, error) { panic("boom") }

func (p *renderPanicPage) HandleClientEvent(_ interpreter.Ctx, state any, _ component.Event) (any, error) {
	return state, nil
}

func (p *renderPanicPage) HandleServerEvent(_ interpreter.Ctx, state any, _ interpreter.ServerEvent) (any, error) {
	return state, nil
}

// TestDeadRenderReportsAPanic checks the phase, panic text, mounted state and frames.
func TestDeadRenderReportsAPanic(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	html, r := interpreter.DeadRender(&renderPanicPage{Left: 2}, lv)
	if html != "" || r == nil || r.Phase != interpreter.PhaseDeadRender || r.Message != "panic: boom" ||
		!strings.Contains(r.State, "Left:2") || len(r.Frames) == 0 {
		t.Fatalf("DeadRender = %q, %+v", html, r)
	}
}

// echoPage renders received server-event payloads.
type echoPage struct{ Got []string }

func (p *echoPage) Mount(interpreter.Ctx) (any, error) { return p, nil }

func (p *echoPage) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	t := tree.New([]string{"<p>", "</p>"})
	t.Set(0, tree.Text(strings.Join(p.Got, ",")))
	return t, nil
}

func (p *echoPage) HandleClientEvent(_ interpreter.Ctx, state any, _ component.Event) (any, error) {
	return state, nil
}

func (p *echoPage) HandleServerEvent(_ interpreter.Ctx, state any, e interpreter.ServerEvent) (any, error) {
	p.Got = append(p.Got, fmt.Sprint(e.Payload))
	return p, nil
}

// TestDeadRenderDeliversServerEventsBeforeRender checks event payloads in the HTML.
func TestDeadRenderDeliversServerEventsBeforeRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	html, r := interpreter.DeadRender(&echoPage{}, lv, interpreter.NewServerEvent("lv:x", "hi"))
	if r != nil || html != "<p>hi</p>" {
		t.Fatalf("DeadRender = %q, %+v, want <p>hi</p>", html, r)
	}
}
