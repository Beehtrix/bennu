// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/livectx"
)

// EntryKey returns a dispatch table's key for a method, as Dispatch looks it up.
// form is the form field a form event decodes, or empty.
func EntryKey(method, form string) (string, error) {
	m, err := event.NewMethod(livectx.PageID(), method)
	if err != nil {
		return "", err
	}
	if form != "" {
		m = m.WithParam("for", form)
	}
	return m.Key(), nil
}
