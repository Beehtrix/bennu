// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package tree contains the types and functions for manipulating the result of
// rendering a template to a tree.
package tree

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Tree holds the results of rendering a template: the statics and the dynamic
// values in the slots between them.
type Tree struct {
	Statics []string
	Dyns    []any
}

// New creates a new [Tree] with len(statics)-1 empty dynamic slots.
func New(statics []string) *Tree {
	return &Tree{Statics: statics, Dyns: make([]any, len(statics)-1)}
}

// Set assigns dynamic slot i.
func (t *Tree) Set(i int, v any) { t.Dyns[i] = v }

// MarshalHTML interleaves the statics with the dynamic values into HTML. The
// output is identical to what the template engine renders for the same component
// and state (the dead render).
func (t *Tree) MarshalHTML() ([]byte, error) {
	var b strings.Builder
	for i, s := range t.Statics {
		b.WriteString(s)
		if i >= len(t.Dyns) {
			continue
		}
		d, ok := t.Dyns[i].(string)
		if !ok {
			return nil, fmt.Errorf("tree: unknown dynamic %T", t.Dyns[i])
		}
		b.WriteString(d)
	}
	return []byte(b.String()), nil
}

// MarshalJSON returns the join payload sent over a WebSocket connection.
// Encoding/json's HTML escaping is turned off; the statics and dynamics keep
// their markup exactly as Phoenix sends it.
func (t *Tree) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	if err := t.encode(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (t *Tree) encode(b *bytes.Buffer) error {
	b.WriteString(`{"s":`)
	if err := encRaw(b, t.Statics); err != nil {
		return err
	}
	for i, d := range t.Dyns {
		s, ok := d.(string)
		if !ok {
			return fmt.Errorf("tree: unknown dynamic %T", d)
		}
		b.WriteString(`,"`)
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`":`)
		if err := encRaw(b, s); err != nil {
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
