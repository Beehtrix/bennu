// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package test_test

import (
	"net/url"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/fixtures"
	"github.com/bilus/bennu/test"
)

// TestEventReportsAChange checks a ping changes the render and a no-op leaves it.
func TestEventReportsAChange(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/clicker", &url.URL{Path: "/clicker"}, nil, false)
	c := fixtures.NewClicker(make(chan string, 1))
	v := test.NewView(t, lv, fixtures.ClickerPage, c)
	if !v.Event(t, c.Ping) {
		t.Fatal("a ping left the render as it was")
	}
	if v.Event(t, func(bennu.Ctx) {}) {
		t.Fatal("a handler that changes nothing changed the render")
	}
}

// TestJoinIsTheBaseOfTheNextEvent checks an event diffs against the latest join.
func TestJoinIsTheBaseOfTheNextEvent(t *testing.T) {
	lv := bennu.NewCtx(t.Context(), "/clicker", &url.URL{Path: "/clicker"}, nil, false)
	c := fixtures.NewClicker(make(chan string, 1))
	v := test.NewView(t, lv, fixtures.ClickerPage, c)
	c.Pings = 5
	v.Join(t)
	if v.Event(t, func(bennu.Ctx) {}) {
		t.Fatal("the event compared the render with the tree before the join")
	}
}
