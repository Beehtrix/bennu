// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"testing"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/tree"
)

// brokenPage renders one set of statics for the join and another after.
type brokenPage struct{ renders int }

func (p *brokenPage) Mount(livectx.Ctx) (any, error) { return p, nil }

func (p *brokenPage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, nil
}

func (p *brokenPage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

func (p *brokenPage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	p.renders++
	statics := []string{"<p>", "</p>"}
	if p.renders > 1 {
		statics = []string{"<q>", "</q>"}
	}
	t := tree.New(statics)
	t.Set(0, tree.Raw("x"))
	return t, nil
}

func TestEventResendsTheTreeOnChangedStatics(t *testing.T) {
	s := interpreter.New(&brokenPage{})
	if _, dead := s.Handle(event.Join{}); dead {
		t.Fatal("the join went dead")
	}

	effects, dead := s.Handle(event.ClientEvent{})
	if dead {
		t.Fatal("changed statics killed the process")
	}
	morph, ok := effects[0].(effect.Morph)
	if !ok {
		t.Fatalf("replied %+v, want a morph", effects)
	}
	if _, whole := morph.Change.(*tree.Tree); !whole {
		t.Fatalf("the morph carries %T, want the whole tree", morph.Change)
	}
}
