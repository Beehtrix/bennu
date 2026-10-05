// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/livegen"
)

type hello struct{}

// helloTree gives the stateless template the state parameter Handler wants.
func helloTree(lv bennu.Ctx, _ *hello) (*livegen.Tree, error) { return helloPageTree(lv) }

func mountHello(bennu.Ctx) (*hello, error) {
	return &hello{}, nil
}
