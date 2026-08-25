// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package live_test

import (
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
	}{
		{"matching pair", page, mount, false},
		{"page is not a func", "nope", mount, true},
		{"page takes a value", func(state) component.Component { return component.Component{} }, mount, true},
		{"page returns nothing", func(*state) {}, mount, true},
		{"mount is not a func", page, 42, true},
		{"mount takes no Ctx", page, func() (*state, error) { return nil, nil }, true},
		{"mount returns another type", page, func(live.Ctx) (*other, error) { return nil, nil }, true},
		{"mount omits the error", page, func(live.Ctx) *state { return nil }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := recover() != nil; got != tc.panics {
					t.Fatalf("panics = %v, want %v", got, tc.panics)
				}
			}()
			live.NewApp().Handler("probe", tc.page, tc.mount)
		})
	}
}
