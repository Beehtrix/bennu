// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "github.com/bilus/live-templ/live"

type hello struct{}

func helloComponent(*hello) live.Component {
	return live.MustComponent(live.NewComponent(helloPage().Render, helloPageTree))
}

func mountHello(live.Ctx) (*hello, error) {
	return &hello{}, nil
}
