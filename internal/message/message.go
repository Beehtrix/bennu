// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package message defines the messages exchanged between a connection
// and its processes. These values contain data rather than closures or
// interfaces to live types.
package message

import (
	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
)

// Envelope is an event with the ids of the frame that carried it.
type Envelope[T event.Event] struct {
	Event   T
	Topic   string
	JoinRef string
	Ref     string
}

// AnyMessage is an envelope of any event, as a mailbox holds it.
type AnyMessage = Envelope[event.Event]

// JoinMessage is an envelope of a join, a process's first message.
type JoinMessage = Envelope[event.Join]

// NewEnvelope addresses an event with a frame's ids.
func NewEnvelope[T event.Event](topic, joinRef, ref string, e T) Envelope[T] {
	return Envelope[T]{Event: e, Topic: topic, JoinRef: joinRef, Ref: ref}
}

// NewMessage addresses an event of any kind with a frame's ids.
func NewMessage(topic, joinRef, ref string, e event.Event) AnyMessage {
	return NewEnvelope(topic, joinRef, ref, e)
}

// Any returns the envelope with its event as an event.Event.
func (e Envelope[T]) Any() AnyMessage {
	return NewEnvelope[event.Event](e.Topic, e.JoinRef, e.Ref, e.Event)
}

// Reply pairs the process's effects with this message's ids.
func (e Envelope[T]) Reply(effects []effect.Effect) Reply {
	return NewReply(e.Topic, e.JoinRef, e.Ref, effects)
}

// Reply is a process's effects under the ids of the message they answer.
type Reply struct {
	Topic   string
	JoinRef string
	Ref     string
	Effects []effect.Effect
}

// NewReply addresses effects with a frame's ids without requiring a Message.
func NewReply(topic, joinRef, ref string, effects []effect.Effect) Reply {
	return Reply{Topic: topic, JoinRef: joinRef, Ref: ref, Effects: effects}
}
