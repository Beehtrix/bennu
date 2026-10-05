// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package test drives a page in Go tests and benchmarks, without a server or a socket.
package test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/a-h/templ"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/livegen"
)

// DeadRender returns the HTML of page's tree for state, as a dead render writes it.
func DeadRender[T any](tb testing.TB, lv bennu.Ctx, page func(lv bennu.Ctx, state *T) (*livegen.Tree, error), state *T) []byte {
	html, err := deadRender(lv, page, state)
	if err != nil {
		tb.Helper()
		tb.Fatal(err)
	}
	return html
}

// deadRender returns the page's HTML, or why it has none.
func deadRender[T any](lv bennu.Ctx, page func(lv bennu.Ctx, state *T) (*livegen.Tree, error), state *T) ([]byte, error) {
	if err := checkLv(lv); err != nil {
		return nil, err
	}
	if page == nil {
		return nil, errors.New("test: DeadRender has no page")
	}
	t, err := page(lv.WithContext(templ.InitializeContext(lv)), state)
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	if t == nil {
		return nil, errors.New("render: the page returned no tree")
	}
	return t.MarshalHTML(), nil
}

// checkLv returns why lv cannot start a page here, or nil.
func checkLv(lv bennu.Ctx) error {
	switch {
	case lv.Context == nil:
		return errors.New("test: lv has no context; build it with bennu.NewCtx")
	case lv.Connected():
		return errors.New("test: lv is connected; pass the dead render's lv")
	}
	return nil
}
