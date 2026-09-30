// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package engine registers views by name and creates interpreters
// for joined views.
package engine

import (
	"fmt"
	"sync"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/native"
)

// Engine stores the views registered on this node.
type Engine struct {
	mu    sync.Mutex
	views map[string]interpreter.View
}

// New creates an engine with no registered views.
func New() *Engine {
	return &Engine{views: map[string]interpreter.View{}}
}

// Register associates name with v. The name must be nonempty and unique
// within this engine. An empty name or a second registration under the
// same name causes a panic.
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

// NewConn creates a connection to manage client processes.
func (e *Engine) NewConn() *native.Conn {
	return native.NewConn()
}

// BootView creates an interpreter for a registered view and applies opts.
// It returns an error if name is absent from the registry.
func (e *Engine) BootView(name string, opts ...interpreter.Option) (*interpreter.Interpreter, error) {
	e.mu.Lock()
	v, ok := e.views[name]
	e.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown view %q", name)
	}
	return interpreter.New(v, opts...), nil
}
