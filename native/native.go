// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs each process's interpreter in a goroutine, replying
// through an outbox.
package native

import (
	"log"
	"sync"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
)

// mailboxSize bounds one process's buffered messages.
const mailboxSize = 64

// outboxSize bounds the replies waiting for the connection to write them.
const outboxSize = 64

// behaviour is what a process does with its messages: a page's interpreter
// or the development channel's.
type behaviour interface {
	// Handle runs one message and returns its effects and whether the
	// process has ended.
	Handle(m interpreter.Msg) (effects []interpreter.Effect, ended bool)
	// Close ends the process from any goroutine.
	Close()
}

// NewConn returns a client connection without processes.
func NewConn() *Conn {
	return &Conn{
		replies: make(chan message.Reply, outboxSize),
		done:    make(chan struct{}),
		topics:  map[string]*topicWorker{},
	}
}

// Conn is a client connection's set of processes, replying through one
// outbox.
type Conn struct {
	replies chan message.Reply
	done    chan struct{} // closed by Close
	closing sync.Once
	workers sync.WaitGroup

	mu     sync.Mutex
	topics map[string]*topicWorker
}

// Replies is the connection's outbox, what its processes sent.
func (c *Conn) Replies() <-chan message.Reply { return c.replies }

// topicWorker is a topic's process, a goroutine draining a mailbox.
type topicWorker struct {
	interp  behaviour
	topic   string
	joinRef string // the join's, which addresses the process's server events
	mbox    chan message.Message
	stop    chan struct{} // closed by deleteTopic
	done    chan struct{} // closed when run returns
	// monitors are the topics that get a down message when the process ends.
	monitors []string
}

// startTopic starts the process of the join's topic, a goroutine draining its mailbox.
func (c *Conn) startTopic(interp behaviour, join message.Message, monitors []string) *topicWorker {
	w := &topicWorker{
		interp:   interp,
		topic:    join.Topic,
		joinRef:  join.JoinRef,
		mbox:     make(chan message.Message, mailboxSize),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		monitors: monitors,
	}
	c.workers.Add(1)
	go c.run(w)
	return w
}

// run runs a process's messages until it ends, and then tells its monitors.
func (c *Conn) run(w *topicWorker) {
	defer c.workers.Done()
	defer close(w.done)
	defer w.interp.Close()
	var crash *interpreter.CrashReport
	defer func() { c.down(w, crash) }()
	for {
		select {
		case <-w.stop:
			return
		case m := <-w.mbox:
			effects, _ := w.interp.Handle(m.Msg)
			// HOLE(2): end after a crash, keeping its report for the monitors
			effects, casts := splitCasts(effects)
			if len(effects) > 0 && !c.reply(m.Reply(effects)) {
				return
			}
			c.route(w.topic, casts)
		}
	}
}

// splitCasts separates the Casts from a message's other effects.
func splitCasts(effects []interpreter.Effect) (rest []interpreter.Effect, casts []interpreter.Cast) {
	for _, e := range effects {
		if c, ok := e.(interpreter.Cast); ok {
			casts = append(casts, c)
		} else {
			rest = append(rest, e)
		}
	}
	return rest, casts
}

// route delivers each Cast to the process at its topic, as a server event
// from the sender. A Cast to a topic without a process is dropped.
func (c *Conn) route(from string, casts []interpreter.Cast) {
	for _, cast := range casts {
		if w, ok := c.worker(cast.To); ok {
			w.offer(w.serverEvent(from, cast.Payload))
		}
	}
}

// down sends each monitor a down message, with the crash report after a
// crash. It waits for room in the monitor's mailbox, the monitor's end or
// the connection's close.
func (c *Conn) down(w *topicWorker, crash *interpreter.CrashReport) {
	// HOLE(2): send each running monitor a server event with a down message, waiting for room, the monitor's end or the close
}

// serverEvent addresses a payload from the process at a topic to w's process.
func (w *topicWorker) serverEvent(from string, payload any) message.Message {
	return message.NewMessage(w.topic, w.joinRef, "", interpreter.NewServerEvent(from, payload))
}

// offer enqueues m without waiting, and logs the drop when the mailbox is full.
func (w *topicWorker) offer(m message.Message) {
	select {
	case w.mbox <- m:
	default:
		log.Printf("native: mailbox full on %s, dropping %T", w.topic, m.Msg)
	}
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

// Spawn starts the topic's process over the interpreter and delivers the
// join to it. The monitors are the topics that get a down message when the
// process ends. A message that is not a join is a wiring bug: Spawn logs it
// and closes the interpreter.
func (c *Conn) Spawn(interp behaviour, m message.Message, monitors ...string) {
	if _, ok := m.Msg.(interpreter.Join); !ok {
		log.Printf("native: spawn %s: want a join, got %T", m.Topic, m.Msg)
		interp.Close()
		return
	}
	w := c.startTopic(interp, m, monitors)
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
	if w, ok := c.worker(m.Topic); ok {
		w.offer(m)
	}
}

// worker returns the process at the topic.
func (c *Conn) worker(topic string) (*topicWorker, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, ok := c.topics[topic]
	return w, ok
}

// deleteTopic ends the topic's process, stops its loop, and forgets it.
// Callers hold c.mu.
func (c *Conn) deleteTopic(topic string) {
	if w, ok := c.topics[topic]; ok {
		w.interp.Close()
		close(w.stop)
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
