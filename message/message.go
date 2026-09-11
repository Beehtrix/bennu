// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package message defines the messages between a connection and a live
// page's process, in both directions. They are plain data, with no closures
// and no interfaces to live types.
package message

import (
	"maps"

	"github.com/bilus/live-templ/tree"
)

// Msg represents what a live page's process acts on. The set below defines
// the whole protocol.
type Msg interface{ isMsg() }

// Message is a Msg with the ids of the frame that carried it.
type Message struct {
	Msg
	Topic   string
	JoinRef string
	Ref     string
}

// NewMessage addresses a payload with a frame's ids.
func NewMessage(topic, joinRef, ref string, m Msg) Message {
	return Message{Msg: m, Topic: topic, JoinRef: joinRef, Ref: ref}
}

// Reply pairs the process's effects with this message's ids.
func (m Message) Reply(effects []Effect) Reply {
	return newReply(m.Topic, m.JoinRef, m.Ref, effects)
}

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

// ClientEvent represents a browser event: the handler's name, and the values
// the element carried in its phx-value attributes.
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

// Effect is what a message produced in the process.
type Effect interface {
	// Accept calls the visitor's method for the effect's kind.
	Accept(v effectVisitor)
	isEffect()
}

// effectVisitor has a method per kind of effect.
type effectVisitor interface {
	VisitRender(r Render)
	VisitMorph(m Morph)
	VisitCrash(c Crash)
}

// Render is the page's tree, a join's effect.
type Render struct{ Tree *tree.Tree }

// Morph is the slots an event changed.
type Morph struct{ Slots tree.Diff }

// Crash is the process's end.
type Crash struct{}

func NewRender(t *tree.Tree) Render { return Render{Tree: t} }

func NewMorph(d tree.Diff) Morph { return Morph{Slots: d} }

func (r Render) Accept(v effectVisitor) { v.VisitRender(r) }

func (m Morph) Accept(v effectVisitor) { v.VisitMorph(m) }

func (c Crash) Accept(v effectVisitor) { v.VisitCrash(c) }

func (Render) isEffect() {}
func (Morph) isEffect()  {}
func (Crash) isEffect()  {}

// Reply is a process's effects under the ids of the message they answer.
type Reply struct {
	Topic   string
	JoinRef string
	Ref     string
	Effects []Effect
}

func newReply(topic, joinRef, ref string, effects []Effect) Reply {
	return Reply{Topic: topic, JoinRef: joinRef, Ref: ref, Effects: effects}
}
