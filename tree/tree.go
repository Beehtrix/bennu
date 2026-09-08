// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package tree contains the types and functions for manipulating the result of
// rendering a template to a tree.
package tree

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
)

// Tree holds the results of rendering a template: the statics and the dynamic
// values in the slots between them. A slot holds a =Dyn=, and a =Dyn= is a
// string: the value templ already escaped, ready to concatenate.
// Dyn is a slot's value.
type Dyn interface {
	// HTML is the slot's contribution to the stitched markup, escaped
	// already.
	HTML() string
	// wire writes the slot's wire form.
	wire(b *bytes.Buffer) error
	// compare is the slot's change from old, or nil for the same value.
	compare(old Dyn) (change, error)
}

// text is a slot holding escaped markup.
type text string

func (t text) HTML() string { return string(t) }

func (t text) wire(b *bytes.Buffer) error { return encRaw(b, string(t)) }

// Text is the slot for a template's expression, escaped the way templ
// escapes one.
func Text(v any) Dyn { return text(html.EscapeString(fmt.Sprint(v))) }

// Raw is the slot for markup a caller escaped itself.
func Raw(s string) Dyn { return text(s) }

// If is the slot for a boolean attribute: s when the condition holds,
// nothing otherwise.
func If(cond bool, s string) Dyn {
	if cond {
		return text(s)
	}
	return text("")
}

type Tree struct {
	Statics []string
	Dyns    []Dyn
}

// New creates a new [Tree] with len(statics)-1 empty dynamic slots.
func New(statics []string) *Tree {
	return &Tree{Statics: statics, Dyns: make([]Dyn, len(statics)-1)}
}

// Set assigns dynamic slot i.
func (t *Tree) Set(i int, v Dyn) { t.Dyns[i] = v }

// HTML is the tree's stitched markup.
func (t *Tree) HTML() string { return string(t.MarshalHTML()) }

// filled is a slot's value, with empty text for a slot nothing filled.
func filled(d Dyn) Dyn {
	if d == nil {
		return text("")
	}
	return d
}

// MarshalHTML interleaves the statics with the dynamic values into HTML. The
// output is identical to what the template engine renders for the same component
// and state (the dead render).
func (t *Tree) MarshalHTML() []byte {
	var b strings.Builder
	for i, s := range t.Statics {
		b.WriteString(s)
		if i < len(t.Dyns) {
			b.WriteString(filled(t.Dyns[i]).HTML())
		}
	}
	return []byte(b.String())
}

// MarshalJSON returns the join payload sent over a WebSocket connection.
// Encoding/json's HTML escaping is turned off; the statics and dynamics keep
// their markup exactly as Phoenix sends it.
func (t *Tree) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	if err := t.wire(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (t *Tree) wire(b *bytes.Buffer) error {
	b.WriteString(`{"s":`)
	if err := encRaw(b, t.Statics); err != nil {
		return err
	}
	for i := range t.Dyns {
		b.WriteString(`,"`)
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`":`)
		if err := filled(t.Dyns[i]).wire(b); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
}

func encRaw(b *bytes.Buffer, v any) error {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	b.Truncate(b.Len() - 1) // drop Encode's trailing newline
	return nil
}
