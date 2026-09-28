// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package stream holds collections the server does not keep between renders.
package stream

import (
	"fmt"
	"iter"
	"net/url"
	"slices"

	"github.com/bilus/live-templ/tree"
)

// Stream is a collection on the client, with the server's pending operations.
type Stream[T any] struct {
	name    string
	key     func(T) any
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

// At puts the row at the index, or last for a negative index.
func At(i int) Option { return func(p *placement) { p.at = max(i, -1) } }

// Limit keeps the client's first n rows, or the last -n when negative.
func Limit(n int) Option { return func(p *placement) { p.limit = n } }

// UpdateOnly patches an existing row and never adds one.
func UpdateOnly() Option { return func(p *placement) { p.updateOnly = true } }

// New returns an empty stream under the name, with a DOM id per key.
func New[T any](name string, key func(T) any) *Stream[T] {
	return &Stream[T]{name: url.PathEscape(name), key: key}
}

// id returns a key's DOM id, the name and the escaped key.
func (s *Stream[T]) id(key any) string {
	return s.name + "-" + url.PathEscape(fmt.Sprint(key))
}

// Insert places an item's row, or replaces the pending insert of its id.
func (s *Stream[T]) Insert(item T, opts ...Option) {
	id := s.id(s.key(item))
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
func (s *Stream[T]) Delete(item T) { s.DeleteKey(s.key(item)) }

// DeleteKey drops the row of the key, and a pending insert of it.
func (s *Stream[T]) DeleteKey(key any) {
	id := s.id(key)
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

// Consume moves the pending operations into a batch, for one render.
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

// Stream returns the batch's operations, for the list.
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
