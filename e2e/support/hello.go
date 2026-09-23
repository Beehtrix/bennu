// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

type hello struct{}

func helloComponent(lv live.Ctx, _ *hello) live.Component {
	return component.Must(component.New(
		helloPage(lv).Render,
		func(context.Context) (*tree.Tree, error) { return helloPageTree(lv) },
	))
}

func mountHello(live.Ctx) (*hello, error) {
	return &hello{}, nil
}
