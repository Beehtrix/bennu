// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"errors"
	"testing"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/tree"
)

// lifetimePage records the Ctx its mount received, and its handler fails.
type lifetimePage struct{ lv livectx.Ctx }

func (p *lifetimePage) Mount(lv livectx.Ctx) (any, error) {
	p.lv = lv
	return p, nil
}

func (p *lifetimePage) Render(livectx.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *lifetimePage) HandleClientEvent(_ livectx.Ctx, state any, _ event.ClientEvent) (any, error) {
	return state, errors.New("scripted failure")
}

func (p *lifetimePage) HandleServerEvent(_ livectx.Ctx, state any, _ event.ServerEvent) (any, error) {
	return state, nil
}

// crashed reports whether effects is the one Crash a dead process replies with.
func crashed(effects []effect.Effect) bool {
	if len(effects) != 1 {
		return false
	}
	_, ok := effects[0].(effect.Crash)
	return ok
}

// TestCloseCancelsTheCtx checks Close ends the Ctx the mount received, and
// that the interpreter ignores what comes after.
func TestCloseCancelsTheCtx(t *testing.T) {
	p := &lifetimePage{}
	s := interpreter.New(p)
	if _, dead := s.Handle(event.Join{}); dead {
		t.Fatal("the join crashed")
	}
	if p.lv.Err() != nil {
		t.Fatal("the Ctx ended before Close")
	}
	s.Close()
	if p.lv.Err() == nil {
		t.Fatal("Close left the Ctx running")
	}
	if _, dead := s.Handle(event.ClientEvent{}); !dead {
		t.Fatal("a closed interpreter handled a message")
	}
}

// TestCrashCancelsTheCtx checks a crash ends the Ctx too.
func TestCrashCancelsTheCtx(t *testing.T) {
	p := &lifetimePage{}
	s := interpreter.New(p)
	s.Handle(event.Join{})
	effects, dead := s.Handle(event.ClientEvent{})
	if !dead || !crashed(effects) {
		t.Fatalf("a failing handler replied %+v, dead=%v; want a crash and dead", effects, dead)
	}
	if p.lv.Err() == nil {
		t.Fatal("the crash left the Ctx running")
	}
}
