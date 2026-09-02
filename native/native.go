// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs each page's interpreter in its own goroutine, fed by a
// buffered mailbox.
package native

import (
	"errors"
	"log"
	"sync"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
)

// Socket is what native needs from the connection's owner: a single
// serialized writer for frames. It stays on the connection's node; only
// messages and frames cross nodes.
type Socket interface {
	WriteFrame(channel.Frame) error
}

// mailboxSize bounds one process's buffered messages.
const mailboxSize = 64

// BootFn turns a verified page id into a fresh interpreter for one
// process. The engine supplies it and resolves ids against its registry.
type BootFn func(pageID string) (*interpreter.Interpreter, error)

// NewConn binds one client connection to the processes started by boot.
// A nil boot or socket is a wiring bug, reported as an error.
func NewConn(boot BootFn, s Socket) (*Conn, error) {
	if boot == nil {
		return nil, errors.New("native: boot must not be nil")
	}
	if s == nil {
		return nil, errors.New("native: socket must not be nil")
	}
	return &Conn{boot: boot, sock: s, topics: map[string]*topicWorker{}}, nil
}

// Conn is one client connection's set of processes. Frames from them go
// through the writer given to NewConn, in emission order per process.
type Conn struct {
	boot BootFn
	sock Socket

	mu     sync.Mutex
	topics map[string]*topicWorker
}

// topicWorker is one topic's process with a mailbox and the goroutine that
// drains it, delivery order in, frames out, one message at a time. It
// keeps the interpreter so that closing the topic can end the process.
type topicWorker struct {
	sess *interpreter.Interpreter
	mbox chan message.Msg
	done chan struct{}
}

// startTopic starts one topic's process: the mailbox, and the goroutine
// that drains it through the interpreter and writes the frames out.
func (c *Conn) startTopic(topic string, sess *interpreter.Interpreter) *topicWorker {
	w := &topicWorker{sess: sess, mbox: make(chan message.Msg, mailboxSize), done: make(chan struct{})}
	go func() {
		defer close(w.done)
		defer sess.Close()
		for m := range w.mbox {
			for _, f := range handle(sess, m, topic) {
				if err := c.sock.WriteFrame(f); err != nil {
					return // connection gone
				}
			}
		}
	}()
	return w
}

// Spawn starts the topic's process and delivers the join to it.
func (c *Conn) Spawn(j message.Join) {
	sess, err := c.boot(j.PageID)
	if err != nil {
		log.Printf("native: spawn %s: %v", j.Topic, err)
		return
	}
	w := c.startTopic(j.Topic, sess)
	c.mu.Lock()
	// rejoin replaces the crashed or stale process
	c.deleteTopic(j.Topic)
	c.topics[j.Topic] = w
	c.mu.Unlock()
	w.mbox <- j
}

// Deliver enqueues m for topic's process, or drops it: unknown topic, a
// closed process, or a full mailbox.
func (c *Conn) Deliver(topic string, m message.Msg) {
	c.mu.Lock()
	w, ok := c.topics[topic]
	c.mu.Unlock()
	if !ok {
		return
	}
	select {
	case w.mbox <- m:
	default:
		log.Printf("native: mailbox full on %s, dropping %T", topic, m)
	}
}

// deleteTopic ends the topic's process, closes its mailbox, and forgets
// it. Callers hold c.mu.
func (c *Conn) deleteTopic(topic string) {
	if w, ok := c.topics[topic]; ok {
		w.sess.Close()
		close(w.mbox)
		delete(c.topics, topic)
	}
}

// CloseSession discards topic's process, if any.
func (c *Conn) CloseSession(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deleteTopic(topic)
}

// Close discards every process of this connection.
func (c *Conn) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for t := range c.topics {
		c.deleteTopic(t)
	}
}

// handle runs one message through the interpreter and contains a panic
// as a phx_error frame on the topic.
func handle(s *interpreter.Interpreter, m message.Msg, topic string) (out []channel.Frame) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("native: process %s panicked: %v", topic, r)
			out = []channel.Frame{{Topic: topic, Event: "phx_error"}}
		}
	}()
	out, _ = s.Handle(m)
	return out
}
