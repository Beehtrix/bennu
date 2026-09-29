// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter_test

import (
	"net/url"
	"slices"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/interpreter"
)

// pathCase is a test case of TestPathValue.
type pathCase struct{ Pattern, Path, Name, Want string }

// TestPathValue checks PathValue's answer for each test case.
func TestPathValue(t *testing.T) {
	for _, c := range testcases.Read[pathCase](t, "testdata/testcases/path-values.yaml") {
		lv := interpreter.NewCtx(t.Context(), c.Pattern, &url.URL{Path: c.Path}, nil, true)
		if got := lv.PathValue(c.Name); got != c.Want {
			t.Errorf("PathValue(%q) over %q and %q = %q, want %q", c.Name, c.Pattern, c.Path, got, c.Want)
		}
	}
}

// TestWithIDJoinsTheIDs checks a nested component's id is the ids joined by slashes,
// the page's is empty, and =WithID= leaves its receiver as it was.
func TestWithIDJoinsTheIDs(t *testing.T) {
	page := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	left := page.WithID("Left")
	if got := left.WithID("Inner").ID().String(); got != "Left/Inner" {
		t.Fatalf("WithID twice gave %q, want Left/Inner", got)
	}
	if page.ID().String() != "" || left.ID().String() != "Left" {
		t.Fatalf("WithID changed its receiver: page %q, left %q", page.ID(), left.ID())
	}
}

// TestWithIDKeepsSiblingsApart checks two components nested in one Ctx keep
// their own ids.
func TestWithIDKeepsSiblingsApart(t *testing.T) {
	page := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	left := page.WithID("Left")
	inner, other := left.WithID("Inner"), left.WithID("Other")
	if inner.ID().String() != "Left/Inner" || other.ID().String() != "Left/Other" {
		t.Fatalf("the siblings got %q and %q, want Left/Inner and Left/Other", inner.ID(), other.ID())
	}
}

// TestWithIDRejectsAnEmptyID checks an empty id panics, since the zero id is
// the page's.
func TestWithIDRejectsAnEmptyID(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("WithID accepted an empty id")
		}
	}()
	interpreter.NewCtx(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true).WithID("")
}

// TestWithIDRejectsASeparator checks an id with a slash panics, since the event
// name could not be split back.
func TestWithIDRejectsASeparator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("WithID accepted an id with a slash")
		}
	}()
	interpreter.NewCtx(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true).WithID("a/b")
}

// TestNextStreamRefCountsPerPage counts a page's refs across its nested components.
func TestNextStreamRefCountsPerPage(t *testing.T) {
	page := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	refs := []string{page.NextStreamRef(), page.WithID("Left").NextStreamRef(), page.NextStreamRef()}
	if want := []string{"0", "1", "2"}; !slices.Equal(refs, want) {
		t.Errorf("the page's refs are %v, want %v", refs, want)
	}
	other := interpreter.NewCtx(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	if got := other.NextStreamRef(); got != "0" {
		t.Errorf("another page's first ref is %q, want 0", got)
	}
}
