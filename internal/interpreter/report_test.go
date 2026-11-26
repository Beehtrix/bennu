// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/safe"
	"github.com/bilus/bennu/internal/tree"
)

// panicPage supplies a client event handler that panics for the test.
type panicPage struct{ Left int }

func (p *panicPage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *panicPage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *panicPage) HandleClientEvent(livectx.Ctx, any, event.ClientEvent) (any, error) {
	panic("boom")
}

func (p *panicPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestCrashReportDescribesAPanic checks the event, state, error and application stack frame.
func TestCrashReportDescribesAPanic(t *testing.T) {
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(event.Join{URL: "/p", ClientURL: "/p"})
	method, err := event.TargetMethod("Boom")
	if err != nil {
		t.Fatal(err)
	}
	effects, _ := s.Handle(event.NewClientEvent(method, map[string][]string{"id": {"7"}}))
	c, ok := effects[0].(effect.Crash)
	if !ok {
		t.Fatalf("the event replied %#v, want a crash", effects)
	}
	r := c.Report
	if r.Phase != interpreter.PhaseClientEvent || r.Event != "Boom" || r.Values["id"] != "7" ||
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

// titlePage fails its render with the error of a template's value.
type titlePage struct{}

func (p *titlePage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *titlePage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	return nil, templ.Error{Err: errors.New("no title"), FileName: "page.templ", Line: 6, Col: 29}
}

func (p *titlePage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, nil
}

func (p *titlePage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestCrashReportNamesTheTemplateOfAValuesError checks that the place of a
// templ.Error is the report's one frame, an application frame.
func TestCrashReportNamesTheTemplateOfAValuesError(t *testing.T) {
	s := interpreter.New(&titlePage{})
	effects, _ := s.Handle(event.Join{URL: "/p", ClientURL: "/p"})
	c, ok := effects[0].(effect.Crash)
	if !ok {
		t.Fatalf("the join replied %#v, want a crash", effects)
	}
	r := c.Report
	if !strings.Contains(r.Message, "no title") {
		t.Fatalf("the message is %q, want the value's error", r.Message)
	}
	want := effect.StackFrame{File: "page.templ", Line: 6, Column: 29}
	if len(r.Frames) != 1 || r.Frames[0] != want {
		t.Fatalf("the frames are %+v, want %+v alone", r.Frames, want)
	}
}

// TestAnInternalCrashReportsItsFrames requires "internal error: boom" and
// an app frame in this file for a panic recovered by safe.Run, reported
// through NewInternalCrash and a Failure sent to a mounted process.
func TestAnInternalCrashReportsItsFrames(t *testing.T) {
	err := safe.Run(func() error { panic("boom") })
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(event.Join{URL: "/p", ClientURL: "/p"})
	failed, _ := s.Handle(event.NewFailure(interpreter.PhaseInternal, err))
	if len(failed) != 1 {
		t.Fatalf("the failure replied %#v, want one crash", failed)
	}
	reported, ok := failed[0].(effect.Crash)
	if !ok {
		t.Fatalf("the failure replied %#v, want a crash", failed[0])
	}
	for _, c := range []effect.Crash{interpreter.NewInternalCrash(err), reported} {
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

func (p *treelessPage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *treelessPage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	if p.Treeless {
		return nil, nil
	}
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *treelessPage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	p.Treeless = true
	return state, nil
}

func (p *treelessPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestRenderWithoutATreeCrashes requires the nil tree's error and the matching
// phase for a nil tree from Render during a dead render, join or client event.
func TestRenderWithoutATreeCrashes(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	if _, r := interpreter.DeadRender(&treelessPage{Treeless: true}, lv); r == nil ||
		r.Phase != interpreter.PhaseDeadRender || r.Message != noTree {
		t.Fatalf("the dead render reported %+v", r)
	}
	joined, _ := interpreter.New(&treelessPage{Treeless: true}).Handle(event.Join{URL: "/p", ClientURL: "/p"})
	wantNoTree(t, joined, interpreter.PhaseJoin)
	s := interpreter.New(&treelessPage{})
	s.Handle(event.Join{URL: "/p", ClientURL: "/p"})
	method, err := event.TargetMethod("Clear")
	if err != nil {
		t.Fatal(err)
	}
	handled, _ := s.Handle(event.NewClientEvent(method, nil))
	wantNoTree(t, handled, interpreter.PhaseClientEvent)
}

// noTree is the error of treelessPage's nil tree.
const noTree = "render: Render returned a nil tree with no error, for state *interpreter_test.treelessPage"

// wantNoTree requires exactly one effect: a crash with phase and noTree.
func wantNoTree(t *testing.T, effects []effect.Effect, phase string) {
	t.Helper()
	if len(effects) != 1 {
		t.Fatalf("got %#v, want one crash", effects)
	}
	if c, ok := effects[0].(effect.Crash); !ok || c.Report.Phase != phase || c.Report.Message != noTree {
		t.Fatalf("got %#v, want a %s crash for a nil tree", effects[0], phase)
	}
}

// collidingPage records two states under one id in every render.
type collidingPage struct{}

func (p *collidingPage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *collidingPage) Render(lv livectx.Ctx, _ any) (*tree.Tree, error) {
	lv.WithField("Left").Target(new(int))
	lv.WithField("Left").Target(new(int))
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *collidingPage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, nil
}

func (p *collidingPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestTwoStatesUnderOneIDCrashTheRender requires a crash naming the id, in the dead render and the join.
func TestTwoStatesUnderOneIDCrashTheRender(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	if _, r := interpreter.DeadRender(&collidingPage{}, lv); r == nil || !strings.Contains(r.Message, "Left") {
		t.Fatalf("the dead render reported %+v, want a crash naming Left", r)
	}
	joined, _ := interpreter.New(&collidingPage{}).Handle(event.Join{URL: "/p", ClientURL: "/p"})
	if len(joined) != 1 {
		t.Fatalf("the join gave %#v, want one crash", joined)
	}
	if c, ok := joined[0].(effect.Crash); !ok || !strings.Contains(c.Report.Message, "Left") {
		t.Fatalf("the join gave %#v, want a crash naming Left", joined[0])
	}
}

// TestAFailureCrashesTheProcess requires a terminal crash with the failure's
// phase, error text and mounted state, followed by no reply to a server event.
func TestAFailureCrashesTheProcess(t *testing.T) {
	s := interpreter.New(&panicPage{Left: 2})
	s.Handle(event.Join{URL: "/p", ClientURL: "/p"})
	effects, ended := s.Handle(event.NewFailure(interpreter.PhaseClientEvent, errors.New("bad payload")))
	if len(effects) != 1 || !ended {
		t.Fatalf("the failure replied %#v, %v, want one crash that ends the process", effects, ended)
	}
	c, ok := effects[0].(effect.Crash)
	if !ok || c.Report.Phase != interpreter.PhaseClientEvent || c.Report.Message != "bad payload" ||
		!strings.Contains(c.Report.State, "Left:2") {
		t.Fatalf("the failure replied %#v, want a client event crash with the state", effects[0])
	}
	if effects, ended := s.Handle(event.NewServerEvent("x", nil)); effects != nil || !ended {
		t.Fatalf("the dead process replied %#v, %v", effects, ended)
	}
}

// renderPanicPage mounts successfully and panics during Render.
type renderPanicPage struct{ Left int }

func (p *renderPanicPage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *renderPanicPage) Render(livectx.Ctx, any) (*tree.Tree, error) { panic("boom") }

func (p *renderPanicPage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, nil
}

func (p *renderPanicPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// TestDeadRenderReportsAPanic checks the phase, panic text, mounted state and frames.
func TestDeadRenderReportsAPanic(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	html, r := interpreter.DeadRender(&renderPanicPage{Left: 2}, lv)
	if html != "" || r == nil || r.Phase != interpreter.PhaseDeadRender || r.Message != "panic: boom" ||
		!strings.Contains(r.State, "Left:2") || len(r.Frames) == 0 {
		t.Fatalf("DeadRender = %q, %+v", html, r)
	}
}
