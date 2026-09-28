// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package stream holds collections the server does not keep between renders.
package stream

import (
	"iter"
	"slices"

	"github.com/bilus/live-templ/tree"
)

// Stream is a collection the client holds, and the operations pending for it.
type Stream[T any] struct {
	name    string
	domID   func(T) string
	pending []entry[T]
	deletes []string
	reset   bool
}

// entry is a pending insert: the row's DOM id and its item.
type entry[T any] struct {
	id   string
	item T
}

func newEntry[T any](id string, item T) entry[T] { return entry[T]{id: id, item: item} }

// New returns an empty stream under the name, its rows placed by domID.
func New[T any](name string, domID func(T) string) *Stream[T] {
	return &Stream[T]{name: name, domID: domID}
}

// Insert appends an item's row, or replaces the pending insert of its id.
func (s *Stream[T]) Insert(item T) {
	id := s.domID(item)
	if id == "" {
		panic("stream: an item's DOM id is empty")
	}
	s.deletes = slices.DeleteFunc(s.deletes, func(d string) bool { return d == id })
	for i := range s.pending {
		if s.pending[i].id == id {
			s.pending[i] = newEntry(id, item)
			return
		}
	}
	s.pending = append(s.pending, newEntry(id, item))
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

// Reset drops every row the client holds and inserts the items.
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
		inserts[i] = tree.NewInsert(e.id)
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
