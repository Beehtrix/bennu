// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/internal/scenarios"
)

func TestPlusNestsTheRightID(t *testing.T) {
	type testCase struct{ Description, Left, Right, ExpectedText string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/id-plus.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			left, err := component.ParseID(c.Left)
			if err != nil {
				t.Fatal(err)
			}
			right, err := component.ParseID(c.Right)
			if err != nil {
				t.Fatal(err)
			}
			if got := left.Plus(right).String(); got != c.ExpectedText {
				t.Errorf("%q plus %q = %q, want %q", c.Left, c.Right, got, c.ExpectedText)
			}
			if got := strings.Join(left.Plus(right).Segments(), "/"); got != c.ExpectedText {
				t.Errorf("the segments read %q, want %q", got, c.ExpectedText)
			}
			if got := left.String(); got != c.Left {
				t.Errorf("Plus changed its receiver to %q, want %q", got, c.Left)
			}
		})
	}
}

func TestNewIDRejects(t *testing.T) {
	type testCase struct{ Description, Segment, ExpectedError string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/id-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := component.NewID("Left", c.Segment)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("NewID answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
