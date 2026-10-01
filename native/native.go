// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package native runs an interpreter goroutine for each process and
// collects their replies in a shared outbox.
package native

import (
	"log"
	"sync"

	"github.com/bilus/live-templ/internal/safe"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
)

// mailboxSize bounds one process's buffered messages.
const mailboxSize = 64

// outboxSize bounds the replies waiting for the connection to write them.
const outboxSize = 64

// NewConn creates an empty connection ready to spawn processes.
func NewConn() *Conn {
	return &Conn{
		replies: make(chan message.Reply, outboxSize),
		done:    make(chan struct{}),
		topics:  map[string]*topicWorker{},
	}
}

// Conn manages the processes attached to a client connection and their
// shared reply channel.
type Conn struct {
	replies chan message.Reply
	done    chan struct{} // closed by Close
	closing sync.Once
	workers sync.WaitGroup

	mu     sync.Mutex
	topics map[string]*topicWorker
}

// Replies returns the shared channel of process replies.
func (c *Conn) Replies() <-chan message.Reply { return c.replies }

// topicWorker holds a topic's interpreter, mailbox and lifecycle channels.
type topicWorker struct {
	interp  *interpreter.Interpreter
	topic   string
	joinRef string // join reference used for server events to this process
	mbox    chan message.Message
	stop    chan struct{} // deleteTopic closes this channel to stop the worker
	done    <-chan error  // safe.Go sends run's result here, then closes the channel
	// monitors lists the topics to notify when this process ends.
	monitors []string
}

// startTopic starts the join's worker through safe.Go.
func (c *Conn) startTopic(interp *interpreter.Interpreter, join message.Message, monitors []string) *topicWorker {
	w := &topicWorker{
		interp:   interp,
		topic:    join.Topic,
		joinRef:  join.JoinRef,
		mbox:     make(chan message.Message, mailboxSize),
		stop:     make(chan struct{}),
		monitors: monitors,
	}
	c.workers.Add(1)
	w.done = safe.Go(func() error { return c.run(w) })
	return w
}

// run recovers loop panics as internal crashes and closes the interpreter.
// It notifies the monitors when the worker ends.
func (c *Conn) run(w *topicWorker) error {
	defer c.workers.Done()
	var crash *interpreter.CrashReport
	err := safe.Run(func() error {
		defer w.interp.Close()
		crash = c.loop(w)
		return nil
	})
	if err != nil {
		crash = c.crashed(w, err)
	}
	c.down(w, crash)
	return err
}

// loop handles messages until the worker stops, a reply is refused or the
// process ends. It returns the crash report, or nil if there is no crash.
func (c *Conn) loop(w *topicWorker) *interpreter.CrashReport {
	for {
		select {
		case <-w.stop:
			return nil
		case m := <-w.mbox:
			effects, ended := w.interp.Handle(m.Msg)
			effects, casts := splitCasts(effects)
			if len(effects) > 0 && !c.reply(m.Reply(effects)) {
				return nil
			}
			c.route(w.topic, casts)
			if ended {
				return crashOf(effects)
			}
		}
	}
}

// crashed logs the worker's panic and replies on its topic with an internal
// crash. It returns the report for down to deliver to the monitors.
func (c *Conn) crashed(w *topicWorker, err error) *interpreter.CrashReport {
	log.Printf("native: %s crashed: %v", w.topic, err)
	crash := interpreter.NewInternalCrash(err)
	// After Close the outbox refuses this reply, and nobody reads it.
	c.reply(message.NewReply(w.topic, w.joinRef, "", []interpreter.Effect{crash}))
	return &crash.Report
}

// splitCasts partitions effects into Casts and all remaining effects.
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

// route sends each Cast as a server event identifying its source topic.
// It discards Casts whose destination has no registered worker.
func (c *Conn) route(from string, casts []interpreter.Cast) {
	for _, cast := range casts {
		if w, ok := c.worker(cast.To); ok {
			w.offer(w.serverEvent(from, cast.Payload))
		}
	}
}

// down sends termination notices and an optional crash report to monitors.
// For each monitor, it waits for mailbox space, the monitor's exit or
// the connection's closure.
func (c *Conn) down(w *topicWorker, crash *interpreter.CrashReport) {
	for _, topic := range w.monitors {
		mon, ok := c.worker(topic)
		if !ok {
			continue
		}
		select {
		case mon.mbox <- mon.serverEvent(w.topic, interpreter.NewDown(crash)):
		case <-mon.done:
		case <-c.done:
		}
	}
}

// crashOf returns the first Crash report in effects, or nil if none exists.
func crashOf(effects []interpreter.Effect) *interpreter.CrashReport {
	for _, e := range effects {
		if c, ok := e.(interpreter.Crash); ok {
			return &c.Report
		}
	}
	return nil
}

// serverEvent wraps a payload for this worker with the sender's topic.
func (w *topicWorker) serverEvent(from string, payload any) message.Message {
	return message.NewMessage(w.topic, w.joinRef, "", interpreter.NewServerEvent(from, payload))
}

// offer queues a message immediately or logs a drop if the mailbox is full.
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

// Spawn starts interp for m's topic and delivers m as its join message.
// The monitor topics receive a Down event when the process ends.
// If m is not a Join, Spawn logs the invalid message and closes interp
// without starting a worker.
func (c *Conn) Spawn(interp *interpreter.Interpreter, m message.Message, monitors ...string) {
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

// Deliver queues m for its topic without waiting for mailbox space.
// It drops messages for unknown topics or full mailboxes.
func (c *Conn) Deliver(m message.Message) {
	if w, ok := c.worker(m.Topic); ok {
		w.offer(m)
	}
}

// worker looks up the registered worker for topic.
func (c *Conn) worker(topic string) (*topicWorker, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, ok := c.topics[topic]
	return w, ok
}

// deleteTopic cancels the interpreter, signals its worker and removes it.
// The caller must hold c.mu.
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
