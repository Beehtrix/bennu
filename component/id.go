// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package component identifies the components nested in a live page.
package component

import (
	"fmt"
	"strings"
)

// ID is an instance id, innermost segment first. The zero ID is the page's.
type ID struct {
	segment string
	outer   *ID
}

// PageID returns the id of the page itself.
func PageID() ID { return ID{} }

// NewID returns the id with the segments, from the page inward.
func NewID(segments ...string) (ID, error) {
	id := PageID()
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
		return PageID(), nil
	}
	return NewID(strings.Split(joined, "/")...)
}

// isPage reports whether id is the page's.
func (id ID) isPage() bool { return id.segment == "" }

// Plus returns the id of other nested inside id.
func (id ID) Plus(other ID) ID {
	if other.isPage() {
		return id
	}
	if id.isPage() {
		return other
	}
	outer := id
	if other.outer != nil {
		outer = id.Plus(*other.outer)
	}
	return ID{segment: other.segment, outer: &outer}
}

// segments returns the id's segments, from the page inward.
func (id ID) segments() []string {
	if id.isPage() {
		return nil
	}
	if id.outer == nil {
		return []string{id.segment}
	}
	return append(id.outer.segments(), id.segment)
}

// String joins the id's segments by slashes.
func (id ID) String() string {
	return strings.Join(id.segments(), "/")
}
