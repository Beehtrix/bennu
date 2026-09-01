// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"context"
	"io"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/tree"
)

// brokenPage renders one set of statics for the join and another after.
type brokenPage struct{ renders int }

func (p *brokenPage) Mount(context.Context, string) (any, error) { return p, nil }

func (p *brokenPage) HandleEvent(state any, _ string) (any, error) { return state, nil }

func (p *brokenPage) View(any) component.Component {
	p.renders++
	statics := []string{"<p>", "</p>"}
	if p.renders > 1 {
		statics = []string{"<q>", "</q>"}
	}
	t := tree.New(statics)
	t.Set(0, tree.Raw("x"))
	return component.Must(component.New(
		func(context.Context, io.Writer) error { return nil },
		func(context.Context) (*tree.Tree, error) { return t, nil },
	))
}

// TestEventCrashesOnChangedStatics checks a render that changes the statics kills
// the process instead of sending a diff the client cannot stitch into the page.
func TestEventCrashesOnChangedStatics(t *testing.T) {
	s := interpreter.New(&brokenPage{})
	if _, dead := s.Handle(message.Join{Topic: "t"}); dead {
		t.Fatal("the join went dead")
	}

	out, dead := s.Handle(message.ClientEvent{Topic: "t", Payload: []byte(`{"event":"E"}`)})
	if !dead {
		t.Fatal("changed statics left the process alive")
	}
	if len(out) != 1 || out[0].Event != "phx_error" {
		t.Fatalf("wrote %+v, want one phx_error", out)
	}
}
