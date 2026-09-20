// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"errors"
	"strings"
)

// id is an instance id: the segments from WithID, innermost first.
type id struct {
	segment string
	outer   *id
}

// pageID returns the id of the page itself.
func pageID() *id { return nil }

// Plus returns the id of the instance that segment names inside i's.
func (i *id) Plus(segment string) (*id, error) {
	if strings.ContainsAny(segment, "/:") {
		return nil, errors.New("an id cannot contain a slash or a colon")
	}
	return &id{segment: segment, outer: i}, nil
}

// segments returns the id's segments, from the page inward.
func (i *id) segments() []string {
	if i == nil {
		return nil
	}
	return append(i.outer.segments(), i.segment)
}

// String joins the id's segments by slashes.
func (i *id) String() string {
	return strings.Join(i.segments(), "/")
}
