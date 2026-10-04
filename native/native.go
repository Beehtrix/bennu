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

// EncodeFn converts a reply to the outbox type, such as encoded frames.
// Workers call it under recovery so failures belong to the replying process.
type EncodeFn[T any] func(message.Reply) (T, error)

// NewConn creates an empty connection ready to spawn processes. Its workers
// call encode before queuing replies, keeping encoding failures per process.
func NewConn[T any](encode EncodeFn[T]) *Conn[T] {
	return &Conn[T]{
		encode:  encode,
		replies: make(chan T, outboxSize),
		done:    make(chan struct{}),
		topics:  map[string]*topicWorker{},
	}
}

// Conn manages the processes attached to a client connection and their
// shared reply channel.
type Conn[T any] struct {
	encode  EncodeFn[T]
	replies chan T
	done    chan struct{} // closed by Close
	closing sync.Once
	workers sync.WaitGroup

	mu     sync.Mutex
	topics map[string]*topicWorker
}

// Replies returns the shared channel of process replies after encoding.
func (c *Conn[T]) Replies() <-chan T { return c.replies }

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
func (c *Conn[T]) startTopic(interp *interpreter.Interpreter, join message.Message, monitors []string) *topicWorker {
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

// run closes the interpreter and notifies monitors when the worker ends.
// It turns loop panics, including encoder panics, and encoding errors into
// internal crashes of this process so other processes can keep running.
func (c *Conn[T]) run(w *topicWorker) error {
	defer c.workers.Done()
	var crash *interpreter.CrashReport
	err := safe.Run(func() error {
		defer w.interp.Close()
		var err error
		crash, err = c.loop(w)
		return err
	})
	if err != nil {
		crash = c.crashed(w, err)
	}
	c.down(w, crash)
	return err
}

// loop handles messages and encodes replies until the worker stops, a reply
// is refused or fails to encode, or the process ends. It returns any crash
// report and encoding error to run, with nil for each absent result.
func (c *Conn[T]) loop(w *topicWorker) (*interpreter.CrashReport, error) {
	for {
		select {
		case <-w.stop:
			return nil, nil
		case m := <-w.mbox:
			effects, ended := w.interp.Handle(m.Msg)
			effects, casts := splitCasts(effects, w.monitors)
			if len(effects) > 0 {
				queued, err := c.reply(m.Reply(effects))
				if err != nil || !queued {
					return nil, err
				}
			}
			c.route(w.topic, casts)
			if ended {
				return crashOf(effects), nil
			}
		}
	}
}

// crashed logs a worker panic or encoding failure and replies with an
// internal crash on the worker's topic. It also returns the report for
// down to deliver to monitors, so they can inspect the failure.
func (c *Conn[T]) crashed(w *topicWorker, err error) *interpreter.CrashReport {
	log.Printf("native: %s crashed: %v", w.topic, err)
	crash := interpreter.NewInternalCrash(err)
	// After Close the outbox refuses this reply, and nobody reads it.
	if _, err := c.reply(message.NewReply(w.topic, w.joinRef, "", []interpreter.Effect{crash})); err != nil {
		log.Printf("native: %s: the crash reply failed to encode: %v", w.topic, err)
	}
	return &crash.Report
}

// splitCasts takes the Casts out of effects, with a Cast of a Warnings
// payload to each monitor for a Warn effect, and returns the reply's effects.
func splitCasts(effects []interpreter.Effect, monitors []string) (rest []interpreter.Effect, casts []interpreter.Cast) {
	for _, e := range effects {
		switch e := e.(type) {
		case interpreter.Cast:
			casts = append(casts, e)
		case interpreter.Warn:
			for _, to := range monitors {
				casts = append(casts, interpreter.NewCast(to, interpreter.NewWarnings(e.List)))
			}
		default:
			rest = append(rest, e)
		}
	}
	return rest, casts
}

// route sends each Cast as a server event identifying its source topic.
// It discards Casts whose destination has no registered worker.
func (c *Conn[T]) route(from string, casts []interpreter.Cast) {
	for _, cast := range casts {
		if w, ok := c.worker(cast.To); ok {
			w.offer(w.serverEvent(from, cast.Payload))
		}
	}
}

// down sends termination notices and an optional crash report to monitors.
// For each monitor, it waits for mailbox space, the monitor's exit or
// the connection's closure.
func (c *Conn[T]) down(w *topicWorker, crash *interpreter.CrashReport) {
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

// offer reports whether m entered the mailbox without waiting for space.
// A full mailbox drops m, logs the drop and returns false.
func (w *topicWorker) offer(m message.Message) bool {
	select {
	case w.mbox <- m:
		return true
	default:
		log.Printf("native: mailbox full on %s, dropping %T", w.topic, m.Msg)
		return false
	}
}

// reply encodes r in the calling worker and queues the result. It returns
// the encoder's error, or false with no error when Close stops a blocked send.
func (c *Conn[T]) reply(r message.Reply) (bool, error) {
	out, err := c.encode(r)
	if err != nil {
		return false, err
	}
	select {
	case c.replies <- out:
		return true, nil
	default:
	}
	select {
	case c.replies <- out:
		return true, nil
	case <-c.done:
		return false, nil
	}
}

// Spawn starts interp for m's topic and delivers m as its join message.
// The monitor topics receive a Down event when the process ends.
// If m is not a Join, Spawn logs the invalid message and closes interp
// without starting a worker.
func (c *Conn[T]) Spawn(interp *interpreter.Interpreter, m message.Message, monitors ...string) {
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

// Deliver returns true when m enters its topic's mailbox without waiting.
// It returns false and drops m when the topic is unknown or its mailbox
// is full.
func (c *Conn[T]) Deliver(m message.Message) bool {
	if w, ok := c.worker(m.Topic); ok {
		return w.offer(m)
	}
	return false
}

// worker looks up the registered worker for topic.
func (c *Conn[T]) worker(topic string) (*topicWorker, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, ok := c.topics[topic]
	return w, ok
}

// deleteTopic cancels the interpreter, signals its worker and removes it.
// The caller must hold c.mu.
func (c *Conn[T]) deleteTopic(topic string) {
	if w, ok := c.topics[topic]; ok {
		w.interp.Close()
		close(w.stop)
		delete(c.topics, topic)
	}
}

// CloseSession discards topic's process, if any.
func (c *Conn[T]) CloseSession(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deleteTopic(topic)
}

// Close discards every process of this connection and ends the replies.
// Closing twice is harmless.
func (c *Conn[T]) Close() {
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
