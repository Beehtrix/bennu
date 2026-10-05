// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
)

// greeter is a page state whose name is a script component's argument.
type greeter struct {
	Name string
}

// Rename gives the greeting another name.
func (g *greeter) Rename(lv bennu.Ctx) { g.Name = "bob" }

func mountGreeter(bennu.Ctx) (*greeter, error) {
	return &greeter{Name: "alice"}, nil
}
