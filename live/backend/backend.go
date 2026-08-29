// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package backend defines the execution seam: how one page's work is
// serialized. The runtime enqueues everything a page does onto that page's
// Executor, and the Executor runs those closures one at a time, in order.
// Implementations decide the mechanics, and that choice stays invisible to
// the runtime.
package backend

// Executor serializes one page's work.
//
// Do enqueues f. Enqueued closures run one at a time, in submission order,
// never concurrently, though the enqueueing itself may block briefly. Do does
// not wait for f. After Close, Do does nothing.
//
// Close stops the executor. An enqueued closure may or may not run first.
// Close is idempotent.
type Executor interface {
	Do(f func())
	Close()
}

// Backend creates one Executor per page and owns whatever those executors
// share: nothing for goroutines, a node for ergo.
type Backend interface {
	// NewExecutor returns a fresh executor for one page.
	NewExecutor() Executor
	// Close releases the shared machinery. Every executor is closed or
	// unusable afterwards. Idempotent.
	Close() error
	// Name identifies the backend in logs.
	Name() string
}
