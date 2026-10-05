// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire

import (
	"strconv"

	"github.com/bilus/bennu/internal/tree"
)

// stream writes a stream's operations after the rows: the ref and this render's inserts.
func (e *encoder) stream(s *tree.StreamOps) {
	e.b.WriteString(`,"stream":[`)
	e.raw(s.Ref)
	e.b.WriteString(`,[`)
	for i, in := range s.Inserts {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteByte('[')
		e.raw(in.ID)
		e.b.WriteByte(',')
		e.b.WriteString(strconv.Itoa(in.At))
		e.b.WriteString(orNull(in.Limit != 0, strconv.Itoa(in.Limit)))
		e.b.WriteString(orNull(in.UpdateOnly, "true"))
		e.b.WriteByte(']')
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

// orNull returns a comma and the text, or null for an unset value.
func orNull(set bool, text string) string {
	if set {
		return "," + text
	}
	return ",null"
}
