// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "maps"

// Msg represents what a live page's process acts on. The set below defines
// the whole protocol.
type Msg interface{ isMsg() }

// Join asks the interpreter to run its connected mount and reply with the
// rendered tree. PageID names the page in the node-local registry; it came
// out of the verified session token, so the server trusts it. URL is the
// dead render's URL, out of the same token. ClientURL is the join payload's
// own, unsigned, and the interpreter checks it against URL before anything
// runs. Session is the dead render's session map, out of the same token.
type Join struct {
	PageID    string
	URL       string
	ClientURL string
	Session   map[string]string
}

// ClientEvent represents a browser event.
type ClientEvent struct {
	// Name is the event's name, which live.On put into the statics and
	// the client sent back.
	Name string

	values map[string]string
}

// NewClientEvent copies the values, so a handler cannot write into them.
func NewClientEvent(name string, values map[string]string) ClientEvent {
	return ClientEvent{Name: name, values: maps.Clone(values)}
}

// Value returns the named value and whether the client sent it.
func (e ClientEvent) Value(key string) (string, bool) {
	v, ok := e.values[key]
	return v, ok
}

func (Join) isMsg()        {}
func (ClientEvent) isMsg() {}
