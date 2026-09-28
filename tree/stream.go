// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

// Stream holds a streamed list's operations for the client.
type Stream struct {
	Ref     string
	Inserts []Insert
	Deletes []string // the DOM ids of the rows to drop
	Reset   bool     // drop every row of the stream before the inserts
}

// Insert is one row's insert, placed by the DOM id the row carries.
type Insert struct{ ID string }

// NewStream returns a stream's operations under its ref.
func NewStream(ref string, inserts []Insert, deletes []string, reset bool) *Stream {
	return &Stream{Ref: ref, Inserts: inserts, Deletes: deletes, Reset: reset}
}

// NewInsert returns the insert of the row with the id.
func NewInsert(id string) Insert { return Insert{ID: id} }

// Empty reports whether the stream has nothing for the client.
func (s *Stream) Empty() bool {
	return len(s.Inserts) == 0 && len(s.Deletes) == 0 && !s.Reset
}

// streamDiff sends a stream's rows whole with its operations, or nothing when idle.
func streamDiff(l *List) (Change, bool) {
	if l.Stream.Empty() {
		return nil, false
	}
	d := ListDiff{Rows: map[int]Change{}, Moves: map[int]int{}, Count: len(l.Rows), Stream: l.Stream}
	for i, row := range l.Rows {
		d.Rows[i] = row
	}
	return d, true
}
