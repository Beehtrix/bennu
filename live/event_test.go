// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live_test

import (
	"fmt"
	"testing"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/read"
)

// TestURLWritesWhatTemplWrites checks =URL= sanitizes a string the way templ
// does and passes a =SafeURL= through unchanged.
func TestURLWritesWhatTemplWrites(t *testing.T) {
	if got, want := live.URL("javascript:alert(1)"), string(templ.URL("javascript:alert(1)")); got != want {
		t.Fatalf("URL sanitized to %q, templ to %q", got, want)
	}
	if got := live.URL(templ.SafeURL("javascript:trusted()")); got != "javascript:trusted()" {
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
	m, err := component.ParseMethod("T:Set")
	if err != nil {
		t.Fatal(err)
	}
	e := component.NewEvent(m, map[string]string{"v": fmt.Sprint(live.Arg(v))})
	got, err := live.Param[T](e, "v")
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
