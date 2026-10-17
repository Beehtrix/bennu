// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
)

// page creates a context for the page /p, connected or not.
func page(t *testing.T, connected bool) livectx.Ctx {
	return livectx.New(t.Context(), "/p", &url.URL{Path: "/p"}, nil, connected)
}

// TestTargetFailsTwoStatesUnderOneID checks a second state under one id fails both renders.
func TestTargetFailsTwoStatesUnderOneID(t *testing.T) {
	for _, connected := range []bool{false, true} {
		lv := page(t, connected)
		lv.WithField("Left").Target(new(int))
		lv.WithField("Left").Target(new(int))
		if err := livectx.RenderError(lv); err == nil || !strings.Contains(err.Error(), "Left") {
			t.Errorf("connected %v: the render's error is %v, want one naming Left", connected, err)
		}
	}
}

// TestTargetTakesOneStateTwice checks one state under one id twice, as from two routes.
func TestTargetTakesOneStateTwice(t *testing.T) {
	lv := page(t, true)
	state := new(int)
	lv.WithField("Left").Target(state)
	lv.WithField("Left").Target(state)
	if err := livectx.RenderError(lv); err != nil {
		t.Fatalf("one state twice gave %v", err)
	}
}

// TestTargetFailsAStateThatIsNoPointer checks a slice fails the render, since == cannot compare it.
func TestTargetFailsAStateThatIsNoPointer(t *testing.T) {
	lv := page(t, true)
	lv.WithField("Items").Target([]int{1})
	if err := livectx.RenderError(lv); err == nil || !strings.Contains(err.Error(), "pointer") {
		t.Fatalf("a slice gave %v, want an error naming the pointer", err)
	}
}

// TestResetRenderClearsTheError checks the next render starts without the last one's error.
func TestResetRenderClearsTheError(t *testing.T) {
	lv := page(t, true)
	lv.WithField("Left").Target(new(int))
	lv.WithField("Left").Target(new(int))
	livectx.ResetRender(lv)
	if err := livectx.RenderError(lv); err != nil {
		t.Fatalf("after ResetRender the error is %v", err)
	}
}
