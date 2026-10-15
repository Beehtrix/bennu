// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package message defines the messages exchanged between a connection
// and its processes. These values contain data rather than closures or
// interfaces to live types.
package message

import "github.com/bilus/bennu/internal/effect"

// Envelope is a payload with the ids of the frame that carried it.
type Envelope[T Msg] struct {
	Msg     T
	Topic   string
	JoinRef string
	Ref     string
}

// AnyMessage is an envelope of any payload, as a mailbox holds it.
type AnyMessage = Envelope[Msg]

// JoinMessage is an envelope of a join, a process's first message.
type JoinMessage = Envelope[Join]

// NewEnvelope addresses a payload with a frame's ids.
func NewEnvelope[T Msg](topic, joinRef, ref string, m T) Envelope[T] {
	return Envelope[T]{Msg: m, Topic: topic, JoinRef: joinRef, Ref: ref}
}

// NewMessage addresses a payload of any kind with a frame's ids.
func NewMessage(topic, joinRef, ref string, m Msg) AnyMessage {
	return NewEnvelope(topic, joinRef, ref, m)
}

// Any returns the envelope with its payload as a Msg.
func (e Envelope[T]) Any() AnyMessage {
	return NewEnvelope[Msg](e.Topic, e.JoinRef, e.Ref, e.Msg)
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
