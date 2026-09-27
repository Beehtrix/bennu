// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component_test

import (
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/internal/testcases"
)

// TestKeySegment checks the escaped form of each key.
func TestKeySegment(t *testing.T) {
	type testCase struct{ Description, Key, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/key-segment.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			if got := component.KeySegment(c.Key); got != c.Expected {
				t.Errorf("KeySegment(%q) = %q, want %q", c.Key, got, c.Expected)
			}
		})
	}
}

// TestKeySegmentFormatsAnInt checks a key that is not a string.
func TestKeySegmentFormatsAnInt(t *testing.T) {
	if got := component.KeySegment(42); got != "42" {
		t.Fatalf("KeySegment(42) = %q, want 42", got)
	}
}

// TestRowKeys reads each segment as a row id, or refuses it.
func TestRowKeys(t *testing.T) {
	type testCase struct{ Description, Segment, Name, ExpectedKeys string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/row-keys.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			keys := component.RowKeys(c.Segment, c.Name)
			got := "none"
			if keys != nil {
				got = strings.Join(keys, ", ")
			}
			if got != c.ExpectedKeys {
				t.Errorf("RowKeys(%q, %q) = %s, want %s", c.Segment, c.Name, got, c.ExpectedKeys)
			}
		})
	}
}

// TestMatchKey compares a matching key, another key, and a key that panics.
func TestMatchKey(t *testing.T) {
	if !component.MatchKey("3", func() any { return 3 }) {
		t.Error("the key 3 did not match its segment")
	}
	if !component.MatchKey("a%2Fb", func() any { return "a/b" }) {
		t.Error("the key a/b did not match its escaped segment")
	}
	if component.MatchKey("3", func() any { return 4 }) {
		t.Error("the key 4 matched the segment 3")
	}
	var owner *struct{ Name string }
	if component.MatchKey("ann", func() any { return owner.Name }) {
		t.Error("a key that panics matched")
	}
}
