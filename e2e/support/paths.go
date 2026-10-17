// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "github.com/bilus/bennu"

// paths reaches one component by two routes.
type paths struct {
	Box pathBox
}

// pathBox holds the component of both routes.
type pathBox struct {
	Inner tick
}

// mountPaths starts with a tick at 0.
func mountPaths(bennu.Ctx) (*paths, error) { return &paths{}, nil }
