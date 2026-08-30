// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs each page's interpreter in its own goroutine, fed by a
// buffered mailbox.
package native

import (
	"log"
	"sync"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/live/interpreter"
	"github.com/bilus/live-templ/live/message"
)

// socket is what native needs from the connection's owner: a single
// serialized writer for frames. It stays on the connection's node; only
// messages and frames cross nodes.
type socket interface {
	WriteFrame(channel.Frame) error
}

// mailboxSize bounds one process's buffered messages.
const mailboxSize = 64

// New returns the goroutines-and-channels backend. boot resolves a page id
// against this node's registry; every node runs the same wiring, and that
// is what makes a process spawnable anywhere.
func New(boot func(pageID string) (*interpreter.Interpreter, bool)) *Backend {
	if boot == nil {
		panic("native: boot must not be nil")
	}
	return &Backend{boot: boot}
}

// Backend owns what every process on this node shares, which is nothing
// but the boot function.
type Backend struct {
	boot func(pageID string) (*interpreter.Interpreter, bool)
}

func (b *Backend) Name() string { return "native" }

// Close releases the backend. Idempotent.
func (b *Backend) Close() error { return nil }

// NewConn binds one client connection to this backend.
func (b *Backend) NewConn(s socket) *Conn {
	if s == nil {
		panic("native: socket must not be nil")
	}
	return &Conn{boot: b.boot, sock: s, topics: map[string]*topicWorker{}}
}

// Conn is the backend's view of one client connection. Frames from this
// connection's processes go through the writer given to NewConn, in
// emission order per process.
type Conn struct {
	boot func(pageID string) (*interpreter.Interpreter, bool)
	sock socket

	mu       sync.Mutex
	topics map[string]*topicWorker
}

// topicWorker is one topic's process with a mailbox and the goroutine that
// drains it, delivery order in, frames out, one message at a time.
type topicWorker struct {
	mbox chan message.Msg
	done chan struct{}
}

// startTopic starts one topic's process: the mailbox, and the goroutine
// that drains it through the interpreter and writes the frames out.
func (c *Conn) startTopic(topic string, sess *interpreter.Interpreter) *topicWorker {
	w := &topicWorker{mbox: make(chan message.Msg, mailboxSize), done: make(chan struct{})}
	go func() {
		defer close(w.done)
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
	sess, ok := c.boot(j.PageID)
	if !ok {
		log.Printf("native: no page %q", j.PageID)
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

// deleteTopic closes the topic's process and forgets it. Callers hold c.mu.
func (c *Conn) deleteTopic(topic string) {
	if w, ok := c.topics[topic]; ok {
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
