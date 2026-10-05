// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu_test

import (
	"net/url"
	"testing"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/interpreter"
)

type probe struct{}

func (p *probe) Inc(bennu.Ctx) {}

type profile struct{}

// TestOnNamesTheReceiverType checks an event name holds the receiver type, method
// and the id from lv.
func TestOnNamesTheReceiverType(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	p := &probe{}
	if got := bennu.On(lv, p.Inc); got != "probe:Inc" {
		t.Fatalf("On gave %q, want probe:Inc", got)
	}
	if got := bennu.On(lv.WithID("Left"), p.Inc); got != "Left/probe:Inc" {
		t.Fatalf("On under an id gave %q, want Left/probe:Inc", got)
	}
}

// TestOnRejectsAFunction checks =On= panics on a function that is not a method
// value.
func TestOnRejectsAFunction(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	defer func() {
		if recover() == nil {
			t.Fatal("On accepted a plain function")
		}
	}()
	bennu.On(lv, func(bennu.Ctx) {})
}

// TestForNamesTheFieldType checks =For= names a field by its type, for values and
// pointers.
func TestForNamesTheFieldType(t *testing.T) {
	lv := interpreter.NewCtx(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	var f profile
	if got := bennu.For(lv, f); got != "profile" {
		t.Fatalf("For gave %q, want profile", got)
	}
	if got := bennu.For(lv, &f); got != "profile" {
		t.Fatalf("For on a pointer gave %q, want profile", got)
	}
	if got := bennu.For(lv.WithID("form1"), f); got != "form1/profile" {
		t.Fatalf("For under an id gave %q, want form1/profile", got)
	}
}
