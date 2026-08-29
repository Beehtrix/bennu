// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs each page on its own goroutine, fed by a channel: the
// plainest implementation of the backend seam.
package native

import (
	"log"
	"runtime/debug"
	"sync"
	"sync/atomic"

	"github.com/bilus/live-templ/live/backend"
)

// queueSize bounds one page's buffered work.
const queueSize = 64

// New returns the goroutines-and-channels backend.
func New() backend.Backend {
	return &nativeBackend{}
}

type nativeBackend struct {
	closed atomic.Bool
}

func (b *nativeBackend) NewExecutor() backend.Executor {
	e := &nativeExecutor{
		queue: make(chan func(), queueSize),
		done:  make(chan struct{}),
	}
	if b.closed.Load() {
		// A closed backend hands back an executor born closed, so no
		// drain goroutine leaks.
		e.Close()
		return e
	}
	go e.drain()
	return e
}

func (b *nativeBackend) Close() error {
	b.closed.Store(true)
	return nil
}

func (b *nativeBackend) Name() string { return "native" }

type nativeExecutor struct {
	queue     chan func() // never closed; Close signals through done
	done      chan struct{}
	closeOnce sync.Once
}

// drain runs closures one at a time until Close closes done.
func (e *nativeExecutor) drain() {
	for {
		select {
		case <-e.done:
			return
		case f := <-e.queue:
			contain(f)
		}
	}
}

// contain keeps one closure's panic off the executor goroutine.
func contain(f func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("native: contained a closure panic: %v\n%s", r, debug.Stack())
		}
	}()
	f()
}

// Do enqueues f, or drops it once the executor is closed.
func (e *nativeExecutor) Do(f func()) {
	// Check closed first: after Close returns, Do must do nothing even
	// when the buffer is full, so the send below must stay out of reach.
	select {
	case <-e.done:
		return
	default:
	}
	select {
	case e.queue <- f:
	case <-e.done:
		// Closed while waiting for room; drop f.
	}
}

// Close stops the executor. Safe from inside a running closure.
func (e *nativeExecutor) Close() {
	e.closeOnce.Do(func() { close(e.done) })
}
