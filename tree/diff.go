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
	slots map[int]Dyn
}

var zeroDiff Diff

// Compare returns the slots whose values changed from old to new. Both
// trees must have the same statics; strings are the only dynamics.
func Compare(old, new *Tree) (Diff, error) {
	if len(old.Dyns) != len(new.Dyns) || !slices.Equal(old.Statics, new.Statics) {
		return zeroDiff, errors.New("tree: statics changed between renders")
	}
	d := Diff{slots: map[int]Dyn{}}
	for i, dyn := range new.Dyns {
		if dyn != old.Dyns[i] {
			d.slots[i] = dyn
		}
	}
	return d, nil
}

// MarshalJSON writes the changed slots with their markup raw, the way
// the join payload writes dynamics.
func (d Diff) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for n, i := range slices.Sorted(maps.Keys(d.slots)) {
		if n > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`":`)
		if err := encRaw(&b, d.slots[i]); err != nil {
			return nil, err
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
