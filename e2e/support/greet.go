// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/live"
)

// greeter is a page state whose name is a script component's argument.
type greeter struct {
	Name string
}

// Rename gives the greeting another name.
func (g *greeter) Rename(lv live.Ctx) { g.Name = "bob" }

func mountGreeter(live.Ctx) (*greeter, error) {
	return &greeter{Name: "alice"}, nil
}
