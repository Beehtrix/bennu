// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "github.com/bilus/live-templ/component"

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

// ClientEvent is a component's event, as a message to the page's process.
type ClientEvent struct{ component.Event }

// NewClientEvent wraps a component's event.
func NewClientEvent(e component.Event) ClientEvent { return ClientEvent{Event: e} }

func (Join) isMsg()        {}
func (ClientEvent) isMsg() {}
