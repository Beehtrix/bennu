// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire

import "github.com/bilus/live-templ/tree"

// stream writes a stream's operations after the rows: the ref and this render's inserts.
func (e *encoder) stream(s *tree.Stream) {
	e.b.WriteString(`,"stream":[`)
	e.raw(s.Ref)
	e.b.WriteString(`,[`)
	for i, in := range s.Inserts {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteByte('[')
		e.raw(in.ID)
		e.b.WriteString(`,-1,null,null]`)
	}
	e.b.WriteString(`],[`)
	for i, id := range s.Deletes {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.raw(id)
	}
	e.b.WriteByte(']')
	if s.Reset {
		e.b.WriteString(`,true`)
	}
	e.b.WriteByte(']')
}
