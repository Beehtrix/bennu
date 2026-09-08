// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strconv"
)

// Diff holds the dynamic slots that changed between two renders of one
// page, by slot index.
type Diff struct {
	slots map[int]change
}

// change is a diff's value for a slot.
type change interface{ wire(b *bytes.Buffer) error }

var zeroDiff Diff

// Compare returns the slots whose values changed from old to new. Both
// trees must have the same statics, nested trees included.
func Compare(old, new *Tree) (Diff, error) {
	if len(old.Dyns) != len(new.Dyns) || !slices.Equal(old.Statics, new.Statics) {
		return zeroDiff, errors.New("tree: statics changed between renders")
	}
	d := Diff{slots: map[int]change{}}
	for i, dyn := range new.Dyns {
		c, err := filled(dyn).compare(filled(old.Dyns[i]))
		if err != nil {
			return zeroDiff, err
		}
		if c != nil {
			d.slots[i] = c
		}
	}
	return d, nil
}

func (t text) compare(old Dyn) (change, error) {
	if old == t {
		return nil, nil
	}
	return t, nil
}

func (t *Tree) compare(old Dyn) (change, error) {
	oldTree, ok := old.(*Tree)
	if !ok {
		return t, nil
	}
	sub, err := Compare(oldTree, t)
	if err != nil || len(sub.slots) == 0 {
		return nil, err
	}
	return sub, nil
}

// MarshalJSON writes the changed slots with their markup raw, the way
// the join payload writes dynamics.
func (d Diff) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	if err := d.wire(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (d Diff) wire(b *bytes.Buffer) error {
	b.WriteByte('{')
	for n, i := range slices.Sorted(maps.Keys(d.slots)) {
		if n > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`":`)
		if err := d.slots[i].wire(b); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
}
