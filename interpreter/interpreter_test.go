// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"testing"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/tree"
)

// brokenPage renders one set of statics for the join and another after.
type brokenPage struct{ renders int }

func (p *brokenPage) Mount(interpreter.Ctx) (any, error) { return p, nil }

func (p *brokenPage) HandleEvent(_ interpreter.Ctx, state any, _ message.ClientEvent) (any, error) {
	return state, nil
}

func (p *brokenPage) View(interpreter.Ctx, any) (*tree.Tree, error) {
	p.renders++
	statics := []string{"<p>", "</p>"}
	if p.renders > 1 {
		statics = []string{"<q>", "</q>"}
	}
	t := tree.New(statics)
	t.Set(0, tree.Raw("x"))
	return t, nil
}

func TestEventCrashesOnChangedStatics(t *testing.T) {
	s := interpreter.New(&brokenPage{})
	if _, dead := s.Handle(message.Join{}); dead {
		t.Fatal("the join went dead")
	}

	effects, dead := s.Handle(message.ClientEvent{Name: "E"})
	if !dead {
		t.Fatal("changed statics left the process alive")
	}
	if !crashed(effects) {
		t.Fatalf("replied %+v, want a crash", effects)
	}
}
