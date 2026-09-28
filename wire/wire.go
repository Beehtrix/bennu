// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"

	"github.com/bilus/live-templ/tree"
)

// Rendered writes a tree as the client's rendered map: the statics under
// "s" and each slot under its index, a nested tree as its own map.
func Rendered(t *tree.Tree) ([]byte, error) {
	var b bytes.Buffer
	e := newEncoder(&b)
	e.VisitTree(t)
	e.writeTemplates()
	return b.Bytes(), e.err
}

// encoder is the visitor writing JSON, keeping the first error.
type encoder struct {
	b         *bytes.Buffer
	err       error
	rows      int           // the rows around the value being written
	templates *rowTemplates // the statics written inside rows, for the "p" table
}

func newEncoder(b *bytes.Buffer) *encoder { return &encoder{b: b, templates: newRowTemplates()} }

func (e *encoder) VisitMarkup(m tree.Markup) { e.raw(string(m)) }

func (e *encoder) VisitTree(t *tree.Tree) {
	e.b.WriteString(`{"s":`)
	e.statics(t.Statics)
	if t.Root {
		e.b.WriteString(`,"r":1`)
	}
	for i, d := range t.Dyns {
		e.b.WriteString(`,"`)
		e.b.WriteString(strconv.Itoa(i))
		e.b.WriteString(`":`)
		d.Accept(e)
	}
	e.b.WriteByte('}')
}

// raw writes v as JSON, keeping the first error.
func (e *encoder) raw(v any) {
	if e.err != nil {
		return
	}
	text, err := rawJSON(v)
	if err != nil {
		e.err = err
		return
	}
	e.b.Write(text)
}

// rawJSON encodes v with encoding/json's HTML escaping off, so markup keeps
// its bytes.
func rawJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// VisitList writes a list as the client's keyed comprehension, by position.
func (e *encoder) VisitList(l *tree.List) {
	e.b.WriteString(`{"s":`)
	e.statics(l.Statics)
	e.b.WriteString(`,"k":`)
	indexes := make([]int, len(l.Rows))
	for i := range indexes {
		indexes[i] = i
	}
	e.keyed(indexes, false, len(l.Rows), func(i int) { e.row(l.Rows[i]) })
	if l.Stream != nil {
		e.stream(l.Stream)
	}
	e.b.WriteByte('}')
}

// keyed writes the "k" map with the rows, the move flag and the count.
func (e *encoder) keyed(indexes []int, moved bool, count int, write func(i int)) {
	e.b.WriteByte('{')
	for _, i := range indexes {
		e.b.WriteByte('"')
		e.b.WriteString(strconv.Itoa(i))
		e.b.WriteString(`":`)
		write(i)
		e.b.WriteByte(',')
	}
	if moved {
		e.b.WriteString(`"km":true,`)
	}
	e.b.WriteString(`"kc":`)
	e.b.WriteString(strconv.Itoa(count))
	e.b.WriteByte('}')
}

// row writes a row's dynamics by index, without the list's statics.
func (e *encoder) row(t *tree.Tree) {
	e.rows++
	defer func() { e.rows-- }()
	e.b.WriteByte('{')
	for i, d := range t.Dyns {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteByte('"')
		e.b.WriteString(strconv.Itoa(i))
		e.b.WriteString(`":`)
		d.Accept(e)
	}
	e.b.WriteByte('}')
}

// Diff writes a render's change: the changed slots with their markup raw,
// or a whole tree with its statics.
func Diff(c tree.Change) ([]byte, error) {
	var b bytes.Buffer
	e := newEncoder(&b)
	c.AcceptChange(e)
	e.writeTemplates()
	return b.Bytes(), e.err
}

func (e *encoder) VisitValue(d tree.Dyn) { d.Accept(e) }

func (e *encoder) VisitDiff(d tree.Diff) {
	e.b.WriteByte('{')
	for n, i := range slices.Sorted(maps.Keys(d)) {
		if n > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteByte('"')
		e.b.WriteString(strconv.Itoa(i))
		e.b.WriteString(`":`)
		d[i].AcceptChange(e)
	}
	e.b.WriteByte('}')
}

// VisitListDiff writes the changed rows, new rows whole, the moves and the count.
func (e *encoder) VisitListDiff(d tree.ListDiff) {
	indexes := slices.Sorted(maps.Keys(d.Rows))
	for i := range d.Moves {
		if _, changed := d.Rows[i]; !changed {
			indexes = append(indexes, i)
		}
	}
	slices.Sort(indexes)
	e.b.WriteString(`{"k":`)
	e.keyed(indexes, len(d.Moves) > 0, d.Count, func(i int) {
		from, moved := d.Moves[i]
		change, changed := d.Rows[i]
		if moved && !changed {
			e.b.WriteString(strconv.Itoa(from))
			return
		}
		if moved {
			e.b.WriteByte('[')
			e.b.WriteString(strconv.Itoa(from))
			e.b.WriteByte(',')
		}
		if row, ok := change.(*tree.Tree); ok {
			e.row(row)
		} else {
			change.AcceptChange(e)
		}
		if moved {
			e.b.WriteByte(']')
		}
	})
	if d.Stream != nil {
		e.stream(d.Stream)
	}
	e.b.WriteByte('}')
}
