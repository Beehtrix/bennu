// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

// Stream holds a streamed list's operations for the client, this render's inserts.
type Stream struct {
	Ref     string
	Inserts []Insert
}

// Insert is one row's insert, placed by the DOM id the row carries.
type Insert struct{ ID string }

// NewStream returns a stream's operations under its ref.
func NewStream(ref string, inserts []Insert) *Stream {
	return &Stream{Ref: ref, Inserts: inserts}
}

// NewInsert returns the insert of the row with the id.
func NewInsert(id string) Insert { return Insert{ID: id} }

// Empty reports whether the stream has nothing for the client.
func (s *Stream) Empty() bool { return len(s.Inserts) == 0 }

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
