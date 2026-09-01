// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
)

type hello struct{}

func helloComponent(*hello) component.Component {
	return component.Must(component.New(helloPage().Render, helloPageTree))
}

func mountHello(live.Ctx) (*hello, error) {
	return &hello{}, nil
}
