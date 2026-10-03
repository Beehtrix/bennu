// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"net/url"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/interpreter"
)

// TestTargetRecordsByID checks separate states at Left and Left/Inner and no entry at Right.
func TestTargetRecordsByID(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	left, right := new(int), new(int)
	lv.WithID("Left").Target(left)
	lv.WithID("Left").WithID("Inner").Target(right)
	if got, ok := lv.TargetOf(component.MustID("Left")); !ok || got != left {
		t.Fatalf("Left gave %v, %v; want the left state", got, ok)
	}
	if got, ok := lv.TargetOf(component.MustID("Left", "Inner")); !ok || got != right {
		t.Fatalf("Left/Inner gave %v, %v; want the inner state", got, ok)
	}
	if _, ok := lv.TargetOf(component.MustID("Right")); ok {
		t.Fatal("Right gave a state, want none")
	}
}

// TestTargetSkipsThePageAndTheDeadRender checks that Target ignores empty ids and dead renders.
func TestTargetSkipsThePageAndTheDeadRender(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, true)
	lv.Target(new(int))
	if _, ok := lv.TargetOf(component.NoID()); ok {
		t.Fatal("the page's empty id has a state, want none")
	}
	dead := interpreter.NewCtx(t.Context(), "/p", &url.URL{Path: "/p"}, nil, false)
	dead.WithID("Left").Target(new(int))
	if _, ok := dead.TargetOf(component.MustID("Left")); ok {
		t.Fatal("a dead render recorded a state, want none")
	}
}
