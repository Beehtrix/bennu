// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
)

// NewComponentID returns the id with the segments, or an error for an empty
// segment or one holding a slash or a colon.
func NewComponentID(segments ...string) (bennu.ComponentID, error) {
	return livectx.NewID(segments...)
}

// EntryKey returns a dispatch table's key for a method of the type, as Dispatch looks it up.
func EntryKey(typeName, method string) (string, error) {
	base, err := event.NewBaseType(typeName)
	if err != nil {
		return "", err
	}
	m, err := event.NewMethod(event.NewReceiver(livectx.PageID(), base), method)
	if err != nil {
		return "", err
	}
	return m.Key(), nil
}
