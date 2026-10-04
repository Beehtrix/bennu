// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/livegen"
)

type hello struct{}

// helloTree gives the stateless template the state parameter Handler wants.
func helloTree(lv live.Ctx, _ *hello) (*livegen.Tree, error) { return helloPageTree(lv) }

func mountHello(live.Ctx) (*hello, error) {
	return &hello{}, nil
}
