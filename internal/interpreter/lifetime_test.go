// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"errors"
	"testing"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/tree"
)

// lifetimePage records the Ctx its mount received, and its handler fails.
type lifetimePage struct{ lv interpreter.Ctx }

func (p *lifetimePage) Mount(lv interpreter.Ctx) (any, error) {
	p.lv = lv
	return p, nil
}

func (p *lifetimePage) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>x</p>"}), nil
}

func (p *lifetimePage) HandleClientEvent(_ interpreter.Ctx, state any, _ message.Event) (any, error) {
	return state, errors.New("scripted failure")
}

func (p *lifetimePage) HandleServerEvent(_ interpreter.Ctx, state any, _ message.ServerEvent) (any, error) {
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
	if _, dead := s.Handle(message.Join{}); dead {
		t.Fatal("the join crashed")
	}
	if p.lv.Err() != nil {
		t.Fatal("the Ctx ended before Close")
	}
	s.Close()
	if p.lv.Err() == nil {
		t.Fatal("Close left the Ctx running")
	}
	if _, dead := s.Handle(message.Event{}); !dead {
		t.Fatal("a closed interpreter handled a message")
	}
}

// TestCrashCancelsTheCtx checks a crash ends the Ctx too.
func TestCrashCancelsTheCtx(t *testing.T) {
	p := &lifetimePage{}
	s := interpreter.New(p)
	s.Handle(message.Join{})
	effects, dead := s.Handle(message.Event{})
	if !dead || !crashed(effects) {
		t.Fatalf("a failing handler replied %+v, dead=%v; want a crash and dead", effects, dead)
	}
	if p.lv.Err() == nil {
		t.Fatal("the crash left the Ctx running")
	}
}
