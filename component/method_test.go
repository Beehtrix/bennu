// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/internal/testcases"
)

func TestParseMethodReadsTheParts(t *testing.T) {
	type testCase struct{ Description, Name, ExpectedID, ExpectedType, ExpectedName, ExpectedKey string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/methods.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			m, err := component.ParseMethod(c.Name)
			if err != nil {
				t.Fatal(err)
			}
			if m.ID.String() != c.ExpectedID || m.Type != c.ExpectedType || m.Name != c.ExpectedName {
				t.Errorf("parsed %q, %q and %q, want %q, %q and %q", m.ID, m.Type, m.Name, c.ExpectedID, c.ExpectedType, c.ExpectedName)
			}
			if got := m.Key(); got != c.ExpectedKey {
				t.Errorf("Key() = %q, want %q", got, c.ExpectedKey)
			}
			if got := m.At(component.NoID()).String(); got != c.ExpectedKey {
				t.Errorf("without an id the method reads %q, want %q", got, c.ExpectedKey)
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
			_, err := component.ParseMethod(c.Name)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("ParseMethod answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}

func TestNewMethodFromFuncReadsTheName(t *testing.T) {
	type testCase struct{ Description, Name, ID, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/methods-from-func.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			id := component.NoID()
			if c.ID != "" {
				id = component.MustID(c.ID)
			}
			m, err := component.NewMethodFromFunc(id, c.Name)
			if err != nil {
				t.Fatal(err)
			}
			if got := m.String(); got != c.Expected {
				t.Errorf("NewMethodFromFunc(%s) = %s, want %s", c.Name, got, c.Expected)
			}
		})
	}
}

func TestNewMethodFromFuncRejects(t *testing.T) {
	type testCase struct{ Description, Name, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/method-from-func-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := component.NewMethodFromFunc(component.NoID(), c.Name)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("NewMethodFromFunc answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
