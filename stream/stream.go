// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package stream holds collections the server does not keep between renders.
package stream

import (
	"iter"
	"slices"

	"github.com/bilus/live-templ/tree"
)

// Stream is a collection on the client, with the server's pending operations.
type Stream[T any] struct {
	name    string
	domID   func(T) string
	pending []entry[T]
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

// At puts the row first for 0, last for -1, or at the index.
func At(i int) Option {
	if i < -1 {
		panic("stream: At wants -1, 0 or a position")
	}
	return func(p *placement) { p.at = i }
}

// Limit keeps the client's first n rows, or the last -n for a negative n.
func Limit(n int) Option { return func(p *placement) { p.limit = n } }

// UpdateOnly patches an existing row and never adds one.
func UpdateOnly() Option { return func(p *placement) { p.updateOnly = true } }

// New returns an empty stream under the name, its rows placed by domID.
func New[T any](name string, domID func(T) string) *Stream[T] {
	return &Stream[T]{name: name, domID: domID}
}

// Insert places an item's row, or replaces the pending insert of its id.
func (s *Stream[T]) Insert(item T, opts ...Option) {
	id := s.domID(item)
	if id == "" {
		panic("stream: an item's DOM id is empty")
	}
	s.deletes = slices.DeleteFunc(s.deletes, func(d string) bool { return d == id })
	e := newEntry(id, item, newPlacement(opts))
	for i := range s.pending {
		if s.pending[i].id == id {
			s.pending[i] = e
			return
		}
	}
	s.pending = append(s.pending, e)
}

// Delete drops the item's row.
func (s *Stream[T]) Delete(item T) { s.DeleteID(s.domID(item)) }

// DeleteID drops the row with the DOM id, and a pending insert of it.
func (s *Stream[T]) DeleteID(id string) {
	s.pending = slices.DeleteFunc(s.pending, func(e entry[T]) bool { return e.id == id })
	if !slices.Contains(s.deletes, id) {
		s.deletes = append(s.deletes, id)
	}
}

// Reset drops every row on the client and inserts the items.
func (s *Stream[T]) Reset(items ...T) {
	s.pending, s.deletes, s.reset = nil, nil, true
	for _, item := range items {
		s.Insert(item)
	}
}

// Items yields the pending inserts, the DOM id first, and consumes nothing.
func (s *Stream[T]) Items() iter.Seq2[string, T] { return items(s.pending) }

// Consume drains the pending operations into a batch, for one render.
func (s *Stream[T]) Consume() *Batch[T] {
	b := newBatch(s.name, s.pending, s.deletes, s.reset)
	s.pending, s.deletes, s.reset = nil, nil, false
	return b
}

// Batch is one render's operations, as the tree render reads them.
type Batch[T any] struct {
	name    string
	entries []entry[T]
	deletes []string
	reset   bool
}

func newBatch[T any](name string, entries []entry[T], deletes []string, reset bool) *Batch[T] {
	return &Batch[T]{name: name, entries: entries, deletes: deletes, reset: reset}
}

// Items yields the batch's inserts, the DOM id first.
func (b *Batch[T]) Items() iter.Seq2[string, T] { return items(b.entries) }

// Stream returns the operations the list carries for the client.
func (b *Batch[T]) Stream() *tree.Stream {
	inserts := make([]tree.Insert, len(b.entries))
	for i, e := range b.entries {
		inserts[i] = tree.NewInsert(e.id, e.at, e.limit, e.updateOnly)
	}
	return tree.NewStream(b.name, inserts, b.deletes, b.reset)
}

// items yields entries as DOM id and item pairs.
func items[T any](entries []entry[T]) iter.Seq2[string, T] {
	return func(yield func(string, T) bool) {
		for _, e := range entries {
			if !yield(e.id, e.item) {
				return
			}
		}
	}
}
