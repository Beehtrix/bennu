// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"testing"

	"github.com/bilus/live-templ/internal/scenarios"
	"github.com/bilus/live-templ/interpreter"
)

// joinCase is a row of the join tables, the token's URL and the client's.
type joinCase struct{ Token, Client string }

// TestJoinAcceptsTheClientURL checks that a join with a matching client URL proceeds.
func TestJoinAcceptsTheClientURL(t *testing.T) {
	for _, c := range scenarios.Read[joinCase](t, "testdata/scenarios/joins.yaml") {
		s := interpreter.New(&lifetimePage{})
		if _, dead := s.Handle(interpreter.Join{URL: c.Token, ClientURL: c.Client}); dead {
			t.Errorf("join with token %q and client %q was rejected", c.Token, c.Client)
		}
	}
}

// TestJoinRejectsTheClientURL checks that a join with a mismatched client URL crashes.
func TestJoinRejectsTheClientURL(t *testing.T) {
	for _, c := range scenarios.Read[joinCase](t, "testdata/scenarios/rejected-joins.yaml") {
		s := interpreter.New(&lifetimePage{})
		effects, dead := s.Handle(interpreter.Join{URL: c.Token, ClientURL: c.Client})
		if !dead || !crashed(effects) {
			t.Errorf("join with token %q and client %q replied %+v, want a crash", c.Token, c.Client, effects)
		}
	}
}
