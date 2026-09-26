// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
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

func greetComponent(lv live.Ctx, g *greeter) live.Component {
	return component.Must(component.New(
		greetPage(lv, g).Render,
		func(context.Context) (*tree.Tree, error) {
			return greetPageTree(lv, g)
		},
	))
}
