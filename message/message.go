// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package message defines the messages exchanged between a connection
// and its processes. These values contain data rather than closures or
// interfaces to live types.
package message

import "github.com/bilus/live-templ/interpreter"

// Message is a Msg with the ids of the frame that carried it.
type Message struct {
	interpreter.Msg
	Topic   string
	JoinRef string
	Ref     string
}

// NewMessage addresses a payload with a frame's ids.
func NewMessage(topic, joinRef, ref string, m interpreter.Msg) Message {
	return Message{Msg: m, Topic: topic, JoinRef: joinRef, Ref: ref}
}

// Reply pairs the process's effects with this message's ids.
func (m Message) Reply(effects []interpreter.Effect) Reply {
	return NewReply(m.Topic, m.JoinRef, m.Ref, effects)
}

// Reply is a process's effects under the ids of the message they answer.
type Reply struct {
	Topic   string
	JoinRef string
	Ref     string
	Effects []interpreter.Effect
}

// NewReply addresses effects with a frame's ids without requiring a Message.
func NewReply(topic, joinRef, ref string, effects []interpreter.Effect) Reply {
	return Reply{Topic: topic, JoinRef: joinRef, Ref: ref, Effects: effects}
}
