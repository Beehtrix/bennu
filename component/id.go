// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package component identifies the components nested in a live page.
package component

import (
	"fmt"
	"strings"
)

// ID is a component id, innermost segment first. The zero ID is empty.
type ID struct {
	segment string
	outer   *ID
}

// NoID returns the empty id, which is used as a page ID.
func NoID() ID { return ID{} }

// NewID returns the id with the segments, from the page inward.
func NewID(segments ...string) (ID, error) {
	id := NoID()
	for _, segment := range segments {
		if err := checkPart("an id", segment); err != nil {
			return ID{}, err
		}
		id = id.Plus(ID{segment: segment})
	}
	return id, nil
}

// checkPart rejects a part that is empty or holds a slash or a colon.
func checkPart(what, part string) error {
	if part == "" {
		return fmt.Errorf("%s cannot be empty", what)
	}
	if strings.ContainsAny(part, "/:") {
		return fmt.Errorf("%s cannot contain a slash or a colon: %q", what, part)
	}
	return nil
}

// MustID returns the id with the segments, and panics where NewID fails.
func MustID(segments ...string) ID {
	id, err := NewID(segments...)
	if err != nil {
		panic("live: " + err.Error())
	}
	return id
}

// ParseID returns the id that a slash-joined string names.
func ParseID(joined string) (ID, error) {
	if joined == "" {
		return NoID(), nil
	}
	return NewID(strings.Split(joined, "/")...)
}

// IsEmpty reports whether id has no segments.
func (id ID) IsEmpty() bool { return id.segment == "" }

// Plus returns the id of other nested inside id.
func (id ID) Plus(other ID) ID {
	if other.IsEmpty() {
		return id
	}
	if id.IsEmpty() {
		return other
	}
	outer := id
	if other.outer != nil {
		outer = id.Plus(*other.outer)
	}
	return ID{segment: other.segment, outer: &outer}
}

// Segments returns the id's segments, from the page inward.
func (id ID) Segments() []string {
	if id.IsEmpty() {
		return nil
	}
	if id.outer == nil {
		return []string{id.segment}
	}
	return append(id.outer.Segments(), id.segment)
}

// String joins the id's segments by slashes.
func (id ID) String() string {
	if id.outer == nil {
		return id.segment // an empty id has an empty segment
	}
	return id.outer.String() + "/" + id.segment
}
