// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

// StreamOps holds a streamed list's operations for the client.
type StreamOps struct {
	Ref     string
	Inserts []Insert
	Deletes []string // the DOM ids of the rows to drop
	Reset   bool     // drop every row of the stream before the inserts
}

// Insert is one row's insert, placed by the row's DOM id.
type Insert struct {
	ID         string
	At         int  // 0 first, -1 last, n the position
	Limit      int  // keep the first n rows, the last -n, or all for 0
	UpdateOnly bool // patch an existing row, never add one
}

// NewStream returns a stream's operations under its ref.
func NewStreamOps(ref string, inserts []Insert, deletes []string, reset bool) *StreamOps {
	return &StreamOps{Ref: ref, Inserts: inserts, Deletes: deletes, Reset: reset}
}

// NewInsert returns the insert of the row with the id and its placement.
func NewInsert(id string, at, limit int, updateOnly bool) Insert {
	return Insert{ID: id, At: at, Limit: limit, UpdateOnly: updateOnly}
}

// Empty reports whether the stream has nothing for the client.
func (s *StreamOps) Empty() bool {
	return len(s.Inserts) == 0 && len(s.Deletes) == 0 && !s.Reset
}

// streamDiff sends a stream's rows whole with its operations, or nothing when idle.
func streamDiff(l *List) (Change, bool) {
	if l.stream.Empty() {
		return nil, false
	}
	d := ListDiff{Rows: map[int]Change{}, Moves: map[int]int{}, Count: len(l.rows), Stream: l.stream}
	for i, row := range l.rows {
		d.Rows[i] = row
	}
	return d, true
}
