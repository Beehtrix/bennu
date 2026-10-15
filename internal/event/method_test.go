// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package event_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/testcases"
)

func TestParseMethodReadsTheParts(t *testing.T) {
	type testCase struct{ Description, Name, ExpectedID, ExpectedType, ExpectedName, ExpectedKey string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/methods.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			m, err := event.TargetMethod(c.Name)
			if err != nil {
				t.Fatal(err)
			}
			if m.ID.String() != c.ExpectedID || m.BaseType.String() != c.ExpectedType || m.Name != c.ExpectedName {
				t.Errorf("parsed %q, %q and %q, want %q, %q and %q", m.ID, m.BaseType, m.Name, c.ExpectedID, c.ExpectedType, c.ExpectedName)
			}
			if got := m.Key(); got != c.ExpectedKey {
				t.Errorf("Key() = %q, want %q", got, c.ExpectedKey)
			}
			if got := m.String(); got != c.Name {
				t.Errorf("String() = %q, want %q", got, c.Name)
			}
			if want := strings.TrimSuffix(c.Name, ":"+c.ExpectedName); m.Receiver.String() != want {
				t.Errorf("the receiver reads %q, want %q", m.Receiver, want)
			}
		})
	}
}

func TestParseMethodRejects(t *testing.T) {
	type testCase struct{ Description, Name, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/method-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := event.TargetMethod(c.Name)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("ParseMethod answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
