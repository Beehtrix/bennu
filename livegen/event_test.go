// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/read"
	"github.com/bilus/bennu/livegen"
)

// TestURLWritesWhatTemplWrites checks =URL= sanitizes a string the way templ
// does and passes a =SafeURL= through unchanged.
func TestURLWritesWhatTemplWrites(t *testing.T) {
	if got, want := livegen.URL("javascript:alert(1)"), string(templ.URL("javascript:alert(1)")); got != want {
		t.Fatalf("URL sanitized to %q, templ to %q", got, want)
	}
	if got := livegen.URL(templ.SafeURL("javascript:trusted()")); got != "javascript:trusted()" {
		t.Fatalf("URL rewrote a SafeURL to %q", got)
	}
}

// TestParamReadsWhatTheTreeRenders checks each bindable type survives the round
// trip: formatted the way the tree formats a slot, sent back by the client as a
// string, and read by =Param=.
// roundTrip formats v the way the tree formats a slot, and reads it back
// as T, the way a dispatch table entry reads a value.
func roundTrip[T read.Readable](t *testing.T, v T) {
	t.Helper()
	m, err := event.TargetMethod("T:Set")
	if err != nil {
		t.Fatal(err)
	}
	e := event.NewClientEvent(m, map[string][]string{"v": {fmt.Sprint(livegen.Arg(v))}})
	got, err := livegen.Param[T](e, "v")
	if err != nil {
		t.Fatalf("Param[%T] of %v: %v", v, v, err)
	}
	if got != v {
		t.Fatalf("Param[%T] read %v, want %v", v, got, v)
	}
}

func TestParamReadsWhatTheTreeRenders(t *testing.T) {
	roundTrip(t, "a b")
	roundTrip(t, -3)
	roundTrip(t, int64(1)<<40)
	roundTrip(t, 0.25)
	roundTrip(t, true)
}

// probe is a receiver with a handler method.
type probe struct{}

func (p *probe) Inc(livectx.Ctx) {}

// TestOnNamesTheReceiverType checks an event name holds the receiver type, method
// and the id from lv.
func TestOnNamesTheReceiverType(t *testing.T) {
	lv := livectx.New(t.Context(), "/", &url.URL{Path: "/"}, nil, false)
	p := &probe{}
	if got := livegen.On(lv, "probe:Inc", p.Inc); got != "probe:Inc" {
		t.Fatalf("On gave %q, want probe:Inc", got)
	}
	if got := livegen.On(lv.WithID("Left"), "probe:Inc", p.Inc); got != "Left/probe:Inc" {
		t.Fatalf("On under an id gave %q, want Left/probe:Inc", got)
	}
}
