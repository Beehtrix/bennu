// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"net/url"
	"testing"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/target"
)

// tally is a component that counts its Inc events.
type tally struct{ n int }

func (c *tally) DispatchTable() interpreter.DispatchTable {
	return interpreter.DispatchTable{"tally:Inc": func(interpreter.Ctx, message.Event) error {
		c.n++
		return nil
	}}
}

// send dispatches the named event to a page state with no table of its own.
func send(t *testing.T, lv interpreter.Ctx, name string) {
	t.Helper()
	m, err := target.ParseMethod(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Dispatch(lv, struct{}{}, message.NewEvent(m, nil)); err != nil {
		t.Fatal(err)
	}
}

// TestDispatchReachesTheRecordedComponent checks events at Left and Left/Inner reach their components, and Right none.
func TestDispatchReachesTheRecordedComponent(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	left, inner := &tally{}, &tally{}
	lv.WithID("Left").Target(left)
	lv.WithID("Left").WithID("Inner").Target(inner)
	send(t, lv, "Left/tally:Inc")
	send(t, lv, "Left/Inner/tally:Inc")
	send(t, lv, "Right/tally:Inc")
	if left.n != 1 || inner.n != 1 {
		t.Fatalf("left got %d events and inner %d, want one each", left.n, inner.n)
	}
}

// TestDispatchSkipsThePageAndTheDeadRender checks a component recorded at the page's id or in a dead render gets no event.
func TestDispatchSkipsThePageAndTheDeadRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	page := &tally{}
	lv.Target(page)
	send(t, lv, "tally:Inc")
	dead := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	left := &tally{}
	dead.WithID("Left").Target(left)
	send(t, dead, "Left/tally:Inc")
	if page.n != 0 || left.n != 0 {
		t.Fatalf("the page's component got %d events and the dead render's %d, want none", page.n, left.n)
	}
}
