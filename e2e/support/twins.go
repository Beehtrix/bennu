// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
)

// twins is the page state of /twins, two streams under one name.
type twins struct {
	First  *stream.Stream[string]
	Second *stream.Stream[string]
}

func mountTwins(lv live.Ctx) (*twins, error) {
	return newTwins(lv.PathValue("name")), nil
}

// newTwins returns two streams under the name, with two letters each.
func newTwins(name string) *twins {
	t := &twins{First: stream.New(name, letter), Second: stream.New(name, letter)}
	t.First.Reset([]string{"a", "b"})
	t.Second.Reset([]string{"c", "d"})
	return t
}

// letter returns a letter as its own key.
func letter(l string) any { return l }

// ResetFirst resets the first stream to its letters.
func (t *twins) ResetFirst(lv live.Ctx) {
	t.First.Reset([]string{"a", "b"})
}
