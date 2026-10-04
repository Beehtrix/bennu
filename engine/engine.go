// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package engine runs registered views over client connections and
// signs and verifies their tokens.
package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/token"
)

// Engine holds this node's view registry and token signer, and serves
// client connections.
type Engine struct {
	signer   token.Signer
	mu       sync.Mutex
	views    map[string]interpreter.View
	devtools string // devtools' view name, or "" without development mode
}

// New creates an empty view registry whose tokens secret signs and maxAge expires.
func New(secret []byte, maxAge time.Duration) *Engine {
	return &Engine{
		signer: token.Signer{Secret: secret, MaxAge: maxAge},
		views:  map[string]interpreter.View{},
	}
}

// RegisterView registers v under name for later joins. It panics if name
// is empty or already registered, so each view needs a distinct, nonempty
// name within the engine.
func (e *Engine) RegisterView(name string, v interpreter.View) {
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

// ViewID derives a stable DOM ID from name. The container and the
// engine use the same ID for the client's channel topic.
func ViewID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return "phx-" + hex.EncodeToString(sum[:4])
}

// RegisterDevTools registers v and records name as the devtools view.
// A later call replaces the recorded name; RegisterView still requires
// a nonempty name that has not already been registered.
func (e *Engine) RegisterDevTools(name string, v interpreter.View) {
	e.RegisterView(name, v)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.devtools = name
}

// viewOptions directs a view's warnings to registered devtools.
// Devtools itself, or a view without devtools, gets no options.
func (e *Engine) viewOptions(name string) []interpreter.Option {
	topic, ok := e.devtoolsTopic(name)
	if !ok {
		return nil
	}
	return []interpreter.Option{interpreter.WithWarningsTo(topic)}
}

// viewMonitors names registered devtools as the view's monitor.
// Devtools itself, or a view without devtools, gets no monitors.
func (e *Engine) viewMonitors(name string) []string {
	topic, ok := e.devtoolsTopic(name)
	if !ok {
		return nil
	}
	return []string{topic}
}

// suppressJoinCrash reports whether a failed join on topic gets an empty
// page instead of an error: in development mode, on every topic but
// devtools' own.
func (e *Engine) suppressJoinCrash(topic string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.devtools != "" && topic != "lv:"+ViewID(e.devtools)
}

// devtoolsTopic derives the registered devtools topic from ViewID.
// It returns false if devtools is absent or name identifies devtools.
func (e *Engine) devtoolsTopic(name string) (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.devtools == "" || name == e.devtools {
		return "", false
	}
	return "lv:" + ViewID(e.devtools), true
}
