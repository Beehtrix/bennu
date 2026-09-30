// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire

import (
	"errors"
	"strconv"
)

// rowTemplates holds the statics written inside rows, each array once.
type rowTemplates struct {
	entries []string       // each statics array as JSON, by index
	indexes map[string]int // the index of each array's JSON
}

func newRowTemplates() *rowTemplates { return &rowTemplates{indexes: map[string]int{}} }

// index returns the statics' position among the templates, adding them on first use.
func (r *rowTemplates) index(statics []byte) int {
	i, ok := r.indexes[string(statics)]
	if !ok {
		i = len(r.entries)
		r.entries = append(r.entries, string(statics))
		r.indexes[string(statics)] = i
	}
	return i
}

// statics writes the statics, or their template index inside a row.
func (e *encoder) statics(s []string) {
	if e.rows == 0 {
		e.raw(s)
		return
	}
	text, err := e.json.text(s)
	if err != nil {
		e.err = err
		return
	}
	e.b.WriteString(strconv.Itoa(e.templates.index(text)))
}

// writeTemplates appends the "p" table to the payload's root object, which ends the buffer.
func (e *encoder) writeTemplates() {
	if len(e.templates.entries) == 0 || e.err != nil {
		return
	}
	if e.b.Len() == 0 || e.b.Bytes()[e.b.Len()-1] != '}' {
		e.err = errors.New("wire: internal error: row templates under a payload that is not an object")
		return
	}
	e.b.Truncate(e.b.Len() - 1)
	e.b.WriteString(`,"p":{`)
	for i, entry := range e.templates.entries {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteByte('"')
		e.b.WriteString(strconv.Itoa(i))
		e.b.WriteString(`":`)
		e.b.WriteString(entry)
	}
	e.b.WriteString("}}")
}
