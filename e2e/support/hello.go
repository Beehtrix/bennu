// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type hello struct{}

func helloComponent(*hello) component.Component {
	return component.Must(component.New(helloPage().Render, helloPageTree))
}

func helloPageTree(context.Context) (*tree.Tree, error) {
	return tree.New([]string{`<h1>Hello, world!</h1>`}), nil
}

func mountHello(live.Ctx) (*hello, error) {
	return &hello{}, nil
}
