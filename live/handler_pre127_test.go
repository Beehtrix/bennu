// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package live_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type state struct{}
type other struct{}

func page(live.Ctx, *state) (*tree.Tree, error) { return tree.New([]string{""}), nil }
func mount(live.Ctx) (*state, error)            { return &state{}, nil }

// TestHandlerArgumentShapes pins the contract of Handler: the accepted and the
// rejected argument shapes.
func TestHandlerArgumentShapes(t *testing.T) {
	type pair struct{ page, mount any }
	// pairs holds the page and the mount of each test case, by its name.
	pairs := map[string]pair{
		"matching pair":              {page, mount},
		"page is not a func":         {"nope", mount},
		"page takes a value":         {func(live.Ctx, state) (*tree.Tree, error) { return nil, nil }, mount},
		"page takes no Ctx":          {func(*state) (*tree.Tree, error) { return nil, nil }, mount},
		"page returns nothing":       {func(live.Ctx, *state) {}, mount},
		"page omits the error":       {func(live.Ctx, *state) *tree.Tree { return nil }, mount},
		"mount is not a func":        {page, 42},
		"mount takes no Ctx":         {page, func() (*state, error) { return nil, nil }},
		"mount returns another type": {page, func(live.Ctx) (*other, error) { return nil, nil }},
		"mount omits the error":      {page, func(live.Ctx) *state { return nil }},
	}
	type testCase struct{ Name, Blames string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/handler-shapes.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			p, ok := pairs[c.Name]
			if !ok {
				t.Fatalf("no page and mount for %q", c.Name)
			}
			defer func() {
				r := recover()
				if got, want := r != nil, c.Blames != ""; got != want {
					t.Fatalf("panics = %v, want %v", got, want)
				}
				if c.Blames != "" && !strings.Contains(fmt.Sprint(r), c.Blames+" must be") {
					t.Fatalf("panic %v, want it to blame %s", r, c.Blames)
				}
			}()
			live.NewApp().Handler("/probe", p.page, p.mount)
		})
	}
}
