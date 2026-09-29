// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package engine owns a node's live page registry and boots the
// interpreter behind every joined page.
package engine

import (
	"fmt"
	"sync"

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/native"
)

// Engine holds this node's page registry.
type Engine struct {
	mu    sync.Mutex
	pages map[string]interpreter.Page
}

// New returns an engine with an empty registry.
func New() *Engine {
	return &Engine{pages: map[string]interpreter.Page{}}
}

// Register adds a page under id. It panics on an empty or duplicate id:
// both produce two pages that cannot be told apart, and registration is
// the last moment at which that is visible.
func (e *Engine) Register(id string, p interpreter.Page) {
	if id == "" {
		panic("engine: page id must not be empty")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, taken := e.pages[id]; taken {
		panic(fmt.Sprintf("engine: page id %q registered twice", id))
	}
	e.pages[id] = p
}

// NewConn binds one client connection to this engine's processes.
func (e *Engine) NewConn() *native.Conn {
	return native.NewConn()
}

// BootPage resolves a verified page id into a fresh interpreter over the
// registered page, with the options.
func (e *Engine) BootPage(id string, opts ...interpreter.Option) (*interpreter.Interpreter, error) {
	e.mu.Lock()
	p, ok := e.pages[id]
	e.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown page %q", id)
	}
	return interpreter.New(p, opts...), nil
}

// BootDevTools returns a fresh interpreter for the development channel.
func (e *Engine) BootDevTools() *devtool.Interpreter {
	return devtool.New()
}
