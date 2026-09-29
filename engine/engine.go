// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package engine owns a node's view registry and boots the interpreter
// behind every joined view.
package engine

import (
	"fmt"
	"sync"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/native"
)

// Engine holds this node's view registry.
type Engine struct {
	mu    sync.Mutex
	views map[string]interpreter.View
}

// New returns an engine with an empty registry.
func New() *Engine {
	return &Engine{views: map[string]interpreter.View{}}
}

// Register adds a view under its name. It panics on an empty or a
// duplicate name: both produce two views that cannot be told apart, and
// registration is the last moment at which that is visible.
func (e *Engine) Register(name string, v interpreter.View) {
	if name == "" {
		panic("engine: a view's name must not be empty")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, taken := e.views[name]; taken {
		panic(fmt.Sprintf("engine: view %q registered twice", name))
	}
	e.views[name] = v
}

// NewConn binds one client connection to this engine's processes.
func (e *Engine) NewConn() *native.Conn {
	return native.NewConn()
}

// BootView resolves a verified view name into a fresh interpreter over the
// registered view, with the options.
func (e *Engine) BootView(name string, opts ...interpreter.Option) (*interpreter.Interpreter, error) {
	e.mu.Lock()
	v, ok := e.views[name]
	e.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown view %q", name)
	}
	return interpreter.New(v, opts...), nil
}
