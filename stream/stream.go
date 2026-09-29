// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package stream holds collections the server does not keep between renders.
package stream

import (
	"fmt"
	"iter"
	"log/slog"
	"slices"

	"github.com/bilus/live-templ/tree"
)

// Stream is a collection on the client, with the server's pending operations.
type Stream[T any] struct {
	name    string
	ref     string
	key     func(T) any
	inserts []entry[T]
	deletes []string
	reset   bool
}

// entry is a pending insert of an item under its DOM id.
type entry[T any] struct {
	id   string
	item T
	placement
}

func newEntry[T any](id string, item T, p placement) entry[T] {
	return entry[T]{id: id, item: item, placement: p}
}

// placement holds an insert's position, limit and update-only flag.
type placement struct {
	at         int
	limit      int
	updateOnly bool
}

// newPlacement returns an append without a limit, changed by the options.
func newPlacement(opts []Option) placement {
	p := placement{at: -1}
	for _, opt := range opts {
		opt(&p)
	}
	return p
}

// Option places an insert's row on the client.
type Option func(*placement)

// At puts the row at the index, or last for -1.
func At(i int) Option {
	// HOLE(1): stop warning here, since Consume warns
	if i < -1 {
		slog.Warn("stream: the client adds no row for a position below -1", "at", i)
	}
	return func(p *placement) { p.at = i }
}

// Limit keeps the client's first n rows, or the last -n when negative.
func Limit(n int) Option { return func(p *placement) { p.limit = n } }

// UpdateOnly patches an existing row and never adds one.
func UpdateOnly() Option { return func(p *placement) { p.updateOnly = true } }

// New returns an empty stream under the name, with a DOM id per key.
func New[T any](name string, key func(T) any) *Stream[T] {
	return &Stream[T]{name: name, key: key}
}

// id returns a key's DOM id, the name and the key.
func (s *Stream[T]) id(key any) string {
	return s.name + "-" + fmt.Sprint(key)
}

// Insert records the insert of an item's row.
func (s *Stream[T]) Insert(item T, opts ...Option) {
	s.inserts = append(s.inserts, newEntry(s.id(s.key(item)), item, newPlacement(opts)))
}

// Delete records the delete of the item's row.
func (s *Stream[T]) Delete(item T) { s.DeleteKey(s.key(item)) }

// DeleteKey records the delete of the key's row.
func (s *Stream[T]) DeleteKey(key any) { s.deletes = append(s.deletes, s.id(key)) }

// Reset marks the stream for a reset and inserts the items.
func (s *Stream[T]) Reset(items []T, opts ...Option) {
	s.reset = true
	for _, item := range items {
		s.Insert(item, opts...)
	}
}

// Items yields a row per pending id, the DOM id first, and consumes nothing.
func (s *Stream[T]) Items() iter.Seq2[string, T] { return rows(s.inserts) }

// Refs counts the refs of a page's streams and takes their warnings.
type Refs interface {
	NextStreamRef() string
	Warn(msg string, args ...any)
}

// Consume moves the pending operations into a batch, for one render.
func (s *Stream[T]) Consume(refs Refs) *Batch[T] {
	if s.ref == "" && refs != nil {
		s.ref = refs.NextStreamRef()
	}
	// HOLE(1): warn through refs for each insert at a position below -1
	b := newBatch(s.ref, s.inserts, s.deletes, s.reset)
	s.inserts, s.deletes, s.reset = nil, nil, false
	return b
}

// Batch is one render's operations, as the tree render reads them.
type Batch[T any] struct {
	ref     string
	entries []entry[T]
	deletes []string
	reset   bool
}

func newBatch[T any](ref string, entries []entry[T], deletes []string, reset bool) *Batch[T] {
	return &Batch[T]{ref: ref, entries: entries, deletes: deletes, reset: reset}
}

// Items yields a row per id of the batch, the DOM id first.
func (b *Batch[T]) Items() iter.Seq2[string, T] { return rows(b.entries) }

// Stream returns the batch's operations, the latest first.
func (b *Batch[T]) Stream() *tree.Stream {
	inserts := make([]tree.Insert, 0, len(b.entries))
	for _, e := range slices.Backward(b.entries) {
		inserts = append(inserts, tree.NewInsert(e.id, e.at, e.limit, e.updateOnly))
	}
	deletes := slices.Clone(b.deletes)
	slices.Reverse(deletes)
	return tree.NewStream(b.ref, inserts, deletes, b.reset)
}

// rows yields each DOM id's latest entry, in the order of those entries.
func rows[T any](entries []entry[T]) iter.Seq2[string, T] {
	latest := map[string]int{}
	for i, e := range entries {
		latest[e.id] = i
	}
	return func(yield func(string, T) bool) {
		for i, e := range entries {
			if latest[e.id] == i && !yield(e.id, e.item) {
				return
			}
		}
	}
}
