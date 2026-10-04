// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/target"
)

// NewComponentID returns the id with the segments, or an error for an empty
// segment or one holding a slash or a colon.
func NewComponentID(segments ...string) (live.ComponentID, error) {
	return target.NewID(segments...)
}

// EntryKey returns a dispatch table's key for a method of the type, as Dispatch looks it up.
func EntryKey(typeName, method string) (string, error) {
	base, err := target.NewBaseType(typeName)
	if err != nil {
		return "", err
	}
	m, err := target.NewMethod(target.NewReceiver(target.View(), base), method)
	if err != nil {
		return "", err
	}
	return m.Key(), nil
}
