// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package message defines the messages a live page's process receives. They
// are plain data: strings and bytes, no closures, no interfaces to live types.
package message

// Msg is a message to a live page's process. The set below is the whole
// protocol between the socket and the interpreter.
type Msg interface{ isMsg() }

// Join asks the interpreter to run its connected mount and reply with the
// rendered tree. PageID names the page in the node-local registry; it came
// out of the verified session token, so the server trusts it. URL is the
// dead render's URL, out of the same token. ClientURL is the join payload's
// own, unsigned, and the interpreter checks it against URL before anything
// runs. Session is the dead render's session map, out of the same token.
type Join struct {
	Topic     string
	JoinRef   string
	Ref       string
	PageID    string
	URL       string
	ClientURL string
	Session   map[string]string
}

// ClientEvent represents a browser event frame's payload, undecoded: decoding
// happens in the interpreter.
type ClientEvent struct {
	Topic   string
	JoinRef string
	Ref     string
	Payload []byte
}

func (Join) isMsg()        {}
func (ClientEvent) isMsg() {}
