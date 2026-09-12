// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs each page's interpreter in a goroutine, replying
// through an outbox.
package native

import (
	"errors"
	"log"
	"sync"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
)

// mailboxSize bounds one process's buffered messages.
const mailboxSize = 64

// outboxSize bounds the replies waiting for the connection to write them.
const outboxSize = 64

// BootFn turns a verified page id into a fresh interpreter for one
// process. The engine supplies it and resolves ids against its registry.
type BootFn func(pageID string) (*interpreter.Interpreter, error)

// NewConn binds one client connection to the processes started by boot.
// A nil boot is a wiring bug, reported as an error.
func NewConn(boot BootFn) (*Conn, error) {
	if boot == nil {
		return nil, errors.New("native: boot must not be nil")
	}
	return &Conn{
		boot:    boot,
		replies: make(chan message.Reply, outboxSize),
		done:    make(chan struct{}),
		topics:  map[string]*topicWorker{},
	}, nil
}

// Conn is a client connection's set of processes, replying through one
// outbox.
type Conn struct {
	boot    BootFn
	replies chan message.Reply
	done    chan struct{} // closed by Close
	closing sync.Once
	workers sync.WaitGroup

	mu     sync.Mutex
	topics map[string]*topicWorker
}

// Replies is the connection's inbox, what its processes replied.
func (c *Conn) Replies() <-chan message.Reply { return c.replies }

// topicWorker is a topic's process, a goroutine draining a mailbox.
type topicWorker struct {
	sess *interpreter.Interpreter
	mbox chan message.Message
	done chan struct{}
}

// startTopic starts a topic's process, a goroutine draining its mailbox.
func (c *Conn) startTopic(sess *interpreter.Interpreter) *topicWorker {
	w := &topicWorker{sess: sess, mbox: make(chan message.Message, mailboxSize), done: make(chan struct{})}
	c.workers.Add(1)
	go func() {
		defer c.workers.Done()
		defer close(w.done)
		defer sess.Close()
		for m := range w.mbox {
			effects, _ := sess.Handle(m.Msg)
			if len(effects) == 0 {
				continue
			}
			if !c.reply(m.Reply(effects)) {
				return
			}
		}
	}()
	return w
}

// reply queues a reply, false when the outbox is full and Close has run.
func (c *Conn) reply(r message.Reply) bool {
	select {
	case c.replies <- r:
		return true
	default:
	}
	select {
	case c.replies <- r:
		return true
	case <-c.done:
		return false
	}
}

// Spawn starts the topic's process and delivers the join to it. A
// message that is not a join is a wiring bug, logged and dropped.
func (c *Conn) Spawn(m message.Message) {
	j, ok := m.Msg.(interpreter.Join)
	if !ok {
		log.Printf("native: spawn %s: want a join, got %T", m.Topic, m.Msg)
		return
	}
	sess, err := c.boot(j.PageID)
	if err != nil {
		log.Printf("native: spawn %s: %v", m.Topic, err)
		return
	}
	w := c.startTopic(sess)
	c.mu.Lock()
	// rejoin replaces the crashed or stale process
	c.deleteTopic(m.Topic)
	c.topics[m.Topic] = w
	c.mu.Unlock()
	w.mbox <- m
}

// Deliver enqueues m for its topic's process, or drops it: unknown topic,
// a closed process, or a full mailbox.
func (c *Conn) Deliver(m message.Message) {
	c.mu.Lock()
	w, ok := c.topics[m.Topic]
	c.mu.Unlock()
	if !ok {
		return
	}
	select {
	case w.mbox <- m:
	default:
		log.Printf("native: mailbox full on %s, dropping %T", m.Topic, m.Msg)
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

// Close discards every process of this connection and ends the replies.
// Closing twice is harmless.
func (c *Conn) Close() {
	c.closing.Do(func() {
		c.mu.Lock()
		for t := range c.topics {
			c.deleteTopic(t)
		}
		c.mu.Unlock()
		close(c.done)
		c.workers.Wait()
		close(c.replies)
	})
}
