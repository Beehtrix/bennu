// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/internal/safe"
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

// TestAnInternalCrashReportsItsFrames requires "internal error: boom" and
// an app frame in this file for a panic recovered by safe.Run, reported
// through NewInternalCrash and a Failure sent to a mounted process.
func TestAnInternalCrashReportsItsFrames(t *testing.T) {
	err := safe.Run(func() error { panic("boom") })
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	failed, _ := s.Handle(interpreter.NewFailure(interpreter.PhaseInternal, err))
	if len(failed) != 1 {
		t.Fatalf("the failure replied %#v, want one crash", failed)
	}
	reported, ok := failed[0].(interpreter.Crash)
	if !ok {
		t.Fatalf("the failure replied %#v, want a crash", failed[0])
	}
	for _, c := range []interpreter.Crash{interpreter.NewInternalCrash(err), reported} {
		var app bool
		for _, f := range c.Report.Frames {
			app = app || (!f.Library && strings.HasSuffix(f.File, "report_test.go"))
		}
		if c.Report.Message != "internal error: boom" || !app {
			t.Fatalf("the report is %+v, want the value and an app frame in this file", c.Report)
		}
	}
}

// treelessPage returns no tree after a client event or whenever Treeless
// is set. Until then, it renders a tree.
type treelessPage struct{ Treeless bool }

func (p *treelessPage) Mount(interpreter.Ctx) (any, error) { return p, nil }

func (p *treelessPage) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	if p.Treeless {
		return nil, nil
	}
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *treelessPage) HandleClientEvent(_ interpreter.Ctx, state any, _ component.Event) (any, error) {
	p.Treeless = true
	return state, nil
}

func (p *treelessPage) HandleServerEvent(_ interpreter.Ctx, state any, _ interpreter.ServerEvent) (any, error) {
	return state, nil
}

// TestRenderWithoutATreeCrashes requires the nil tree's error and the matching
// phase for a nil tree from Render during a dead render, join or client event.
func TestRenderWithoutATreeCrashes(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	if _, r := interpreter.DeadRender(&treelessPage{Treeless: true}, lv); r == nil ||
		r.Phase != interpreter.PhaseDeadRender || r.Message != noTree {
		t.Fatalf("the dead render reported %+v", r)
	}
	joined, _ := interpreter.New(&treelessPage{Treeless: true}).Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	wantNoTree(t, joined, interpreter.PhaseJoin)
	s := interpreter.New(&treelessPage{})
	s.Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	method, err := component.ParseMethod("treelessPage:Clear")
	if err != nil {
		t.Fatal(err)
	}
	handled, _ := s.Handle(interpreter.NewClientEvent(component.NewEvent(method, nil)))
	wantNoTree(t, handled, interpreter.PhaseClientEvent)
}

// noTree is the error of treelessPage's nil tree.
const noTree = "render: Render returned a nil tree with no error, for state *interpreter_test.treelessPage"

// wantNoTree requires exactly one effect: a crash with phase and noTree.
func wantNoTree(t *testing.T, effects []interpreter.Effect, phase string) {
	t.Helper()
	if len(effects) != 1 {
		t.Fatalf("got %#v, want one crash", effects)
	}
	if c, ok := effects[0].(interpreter.Crash); !ok || c.Report.Phase != phase || c.Report.Message != noTree {
		t.Fatalf("got %#v, want a %s crash for a nil tree", effects[0], phase)
	}
}

// TestAFailureCrashesTheProcess requires a terminal crash with the failure's
// phase, error text and mounted state, followed by no reply to a server event.
func TestAFailureCrashesTheProcess(t *testing.T) {
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(interpreter.Join{URL: "/p", ClientURL: "/p"})
	effects, ended := s.Handle(interpreter.NewFailure(interpreter.PhaseClientEvent, errors.New("bad payload")))
	if len(effects) != 1 || !ended {
		t.Fatalf("the failure replied %#v, %v, want one crash that ends the process", effects, ended)
	}
	c, ok := effects[0].(interpreter.Crash)
	if !ok || c.Report.Phase != interpreter.PhaseClientEvent || c.Report.Message != "bad payload" ||
		!strings.Contains(c.Report.State, "Left:2") {
		t.Fatalf("the failure replied %#v, want a client event crash with the state", effects[0])
	}
	if effects, ended := s.Handle(interpreter.NewServerEvent("x", nil)); effects != nil || !ended {
		t.Fatalf("the dead process replied %#v, %v", effects, ended)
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
