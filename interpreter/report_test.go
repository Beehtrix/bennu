// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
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
