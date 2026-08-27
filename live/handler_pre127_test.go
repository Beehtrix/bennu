// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package live_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
)

type state struct{}
type other struct{}

func page(*state) component.Component     { return component.Component{} }
func mount(live.Ctx) (*state, error) { return &state{}, nil }

// Rows are the contract: what Handler takes, and what it refuses.
func TestHandlerArgumentShapes(t *testing.T) {
	tests := []struct {
		name   string
		page   any
		mount  any
		panics bool
		// blames names the argument the panic must mention, so a row
		// cannot pass on a panic about the other one.
		blames string
	}{
		{"matching pair", page, mount, false, ""},
		{"page is not a func", "nope", mount, true, "page"},
		{"page takes a value", func(state) component.Component { return component.Component{} }, mount, true, "page"},
		{"page returns nothing", func(*state) {}, mount, true, "page"},
		{"mount is not a func", page, 42, true, "mount"},
		{"mount takes no Ctx", page, func() (*state, error) { return nil, nil }, true, "mount"},
		{"mount returns another type", page, func(live.Ctx) (*other, error) { return nil, nil }, true, "mount"},
		{"mount omits the error", page, func(live.Ctx) *state { return nil }, true, "mount"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if got := r != nil; got != tc.panics {
					t.Fatalf("panics = %v, want %v", got, tc.panics)
				}
				if tc.blames != "" && !strings.Contains(fmt.Sprint(r), tc.blames) {
					t.Fatalf("panic %v, want it to blame %s", r, tc.blames)
				}
			}()
			live.NewApp().Handler("/probe", tc.page, tc.mount)
		})
	}
}
