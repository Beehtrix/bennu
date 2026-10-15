// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx_test

import (
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/testcases"
)

// idOf returns the id of a slash-joined string, the view's for an empty one.
func idOf(t *testing.T, joined string) livectx.ID {
	t.Helper()
	if joined == "" {
		return livectx.PageID()
	}
	id, err := livectx.NewID(strings.Split(joined, "/")...)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestPlusNestsTheRightID(t *testing.T) {
	type testCase struct{ Description, Left, Right, ExpectedText string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/id-plus.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			left, right := idOf(t, c.Left), idOf(t, c.Right)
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
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/id-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := livectx.NewID("Left", c.Segment)
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("NewID answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}
