// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"testing"

	"github.com/bilus/live-templ/component"
)

// TestNewEventCopiesTheValues checks the event keeps its own copy of the values.
func TestNewEventCopiesTheValues(t *testing.T) {
	values := map[string]string{"v": "1"}
	e := component.NewEvent(component.Method{}, values)
	values["v"] = "2"
	if got, sent := e.Value("v"); got != "1" || !sent {
		t.Fatalf("Value(v) = %q, %v, want 1, true", got, sent)
	}
	if _, sent := e.Value("w"); sent {
		t.Fatal("Value(w) reports a value the client did not send")
	}
}
