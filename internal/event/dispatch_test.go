// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package event_test

import (
	"net/url"
	"slices"
	"testing"

	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
)

// tally is a component that counts its Inc events.
type tally struct{ n int }

func (c *tally) DispatchTable() event.Table {
	return event.Table{"Inc": func(livectx.Ctx, event.ClientEvent) error {
		c.n++
		return nil
	}}
}

// send dispatches the named event to a page state with no table of its own.
func send(t *testing.T, lv livectx.Ctx, name string) {
	t.Helper()
	m, err := event.TargetMethod(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := event.DispatchClientEvent(lv, struct{}{}, event.NewClientEvent(m, nil)); err != nil {
		t.Fatal(err)
	}
}

// TestDispatchReachesTheRecordedComponent checks events at Left and Left.Inner reach their components, and Right none.
func TestDispatchReachesTheRecordedComponent(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	left, inner := &tally{}, &tally{}
	lv.WithField("Left").Target(left)
	lv.WithField("Left").WithField("Inner").Target(inner)
	send(t, lv, "Left:Inc")
	send(t, lv, "Left.Inner:Inc")
	send(t, lv, "Right:Inc")
	if left.n != 1 || inner.n != 1 {
		t.Fatalf("left got %d events and inner %d, want one each", left.n, inner.n)
	}
}

// TestDispatchSkipsThePageAndTheDeadRender checks a component recorded at the page's id or in a dead render gets no event.
func TestDispatchSkipsThePageAndTheDeadRender(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	page := &tally{}
	lv.Target(page)
	m, err := event.TargetMethod("Inc")
	if err != nil {
		t.Fatal(err)
	}
	if err := event.DispatchClientEvent(lv, struct{}{}, event.NewClientEvent(m, nil)); err == nil {
		t.Fatal("an event for a page without the entry passed, want an error")
	}
	dead := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	left := &tally{}
	dead.WithField("Left").Target(left)
	send(t, dead, "Left:Inc")
	if page.n != 0 || left.n != 0 {
		t.Fatalf("the page's component got %d events and the dead render's %d, want none", page.n, left.n)
	}
}

// probe records the component id of each handler call's lv.
type probe struct{ ids []string }

func (p *probe) DispatchTable() event.Table {
	return event.Table{"Hit": func(lv livectx.Ctx, _ event.ClientEvent) error {
		p.ids = append(p.ids, lv.ID().String())
		return nil
	}}
}

// TestDispatchReachesAnEscapedID checks an escaped id's event reaches its component, under the render's id.
func TestDispatchReachesAnEscapedID(t *testing.T) {
	lv := livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	for _, id := range []string{"a/b", "50%"} {
		p := &probe{}
		at := lv.WithID(id).Target(p).ID().String()
		send(t, lv, at+":Hit")
		if !slices.Equal(p.ids, []string{at}) {
			t.Errorf("WithID(%q): the handler got the ids %q, want [%q]", id, p.ids, at)
		}
	}
}
