// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package native_test

import (
	"context"
	"io"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live/backend/native"
	"github.com/bilus/live-templ/live/interpreter"
	"github.com/bilus/live-templ/live/message"
	"github.com/bilus/live-templ/tree"
)

// page is a scripted interpreter.Page: it records its joins, and it can
// block, panic, fail, or return a chosen tree.
type page struct {
	mu     sync.Mutex
	urls   []string
	inUse  atomic.Int32
	gate   chan struct{} // non-nil: Mount waits until closed
	panics bool
	err    error
	tree   *tree.Tree
}

func (p *page) Mount(_ context.Context, url string) (component.Component, error) {
	p.inUse.Add(1)
	defer p.inUse.Add(-1)
	if p.gate != nil {
		<-p.gate
	}
	if p.panics {
		panic("scripted page panic")
	}
	p.mu.Lock()
	p.urls = append(p.urls, url)
	p.mu.Unlock()
	if p.err != nil {
		return component.Component{}, p.err
	}
	t := p.tree
	if t == nil {
		t = tree.New([]string{"<p>x</p>"})
	}
	return component.New(
		func(context.Context, io.Writer) error { return nil },
		func(context.Context) (*tree.Tree, error) { return t, nil },
	)
}

func (p *page) joins() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.urls)
}

// registry builds a boot function over a map, handing out one interpreter
// per Boot call so a rejoin gets a fresh one.
func registry(id string, ps ...*page) func(string) (*interpreter.Interpreter, bool) {
	var mu sync.Mutex
	q := ps
	return func(got string) (*interpreter.Interpreter, bool) {
		mu.Lock()
		defer mu.Unlock()
		if got != id || len(q) == 0 {
			return nil, false
		}
		p := q[0]
		if len(q) > 1 {
			q = q[1:]
		}
		return interpreter.New(p), true
	}
}

// sink captures written frames; err makes every write fail.
type sink struct {
	mu     sync.Mutex
	frames []channel.Frame
	err    error
}

func (w *sink) WriteFrame(f channel.Frame) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil {
		return w.err
	}
	w.frames = append(w.frames, f)
	return nil
}

func (w *sink) written() []channel.Frame {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]channel.Frame(nil), w.frames...)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// TestOneProcessRepliesInDeliveryOrder checks replies keep delivery order; state
// has no locks.
func TestOneProcessRepliesInDeliveryOrder(t *testing.T) {
	w := &sink{}
	b := native.New(registry("p", &page{}))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", JoinRef: "1", Ref: "1", PageID: "p"})
	const n = 50
	for i := range n {
		c.Deliver("t", message.ClientEvent{Topic: "t", JoinRef: "1", Ref: strconv.Itoa(100 + i)})
	}

	waitFor(t, "all replies", func() bool { return len(w.written()) == n+1 })
	got := w.written()
	if got[0].Ref != "1" || !strings.Contains(string(got[0].Payload), `"rendered"`) {
		t.Fatalf("first frame is not the join reply: %+v", got[0])
	}
	for i, f := range got[1:] {
		if f.Event != "phx_reply" || f.Ref != strconv.Itoa(100+i) {
			t.Fatalf("reply %d out of order: %+v", i, f)
		}
	}
}

// TestDeliverDoesNotWaitForHandle checks a slow mount cannot stall the
// connection.
func TestDeliverDoesNotWaitForHandle(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	b := native.New(registry("p", p))
	defer b.Close()
	c := b.NewConn(&sink{})
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	returned := make(chan struct{})
	go func() {
		c.Deliver("t", message.ClientEvent{Topic: "t"})
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("Deliver blocked while Handle was running")
	}
	close(p.gate)
}

// TestDeliverAfterCloseSessionDrops checks a leave needs no drain step.
func TestDeliverAfterCloseSessionDrops(t *testing.T) {
	w := &sink{}
	b := native.New(registry("p", &page{}))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the join reply", func() bool { return len(w.written()) == 1 })

	c.CloseSession("t")
	c.Deliver("t", message.ClientEvent{Topic: "t"})
	time.Sleep(50 * time.Millisecond)
	if got := len(w.written()); got != 1 {
		t.Fatalf("%d frames, want the join reply alone", got)
	}
}

// TestCloseIsIdempotent checks calling Close multiple time is acceptable.
func TestCloseIsIdempotent(t *testing.T) {
	b := native.New(registry("p"))
	c := b.NewConn(&sink{})

	c.Close()
	c.Close()
	if err := b.Close(); err != nil {
		t.Fatalf("first backend Close: %v", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("second backend Close: %v", err)
	}
}

// TestCrashedMountEmitsPhxErrorAndGoesDead checks a crash tells the client to
// rejoin.
func TestCrashedMountEmitsPhxErrorAndGoesDead(t *testing.T) {
	w := &sink{}
	b := native.New(registry("p", &page{panics: true}))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", JoinRef: "7", Ref: "7", PageID: "p"})
	waitFor(t, "the phx_error frame", func() bool { return len(w.written()) == 1 })
	f := w.written()[0]
	if f.Event != "phx_error" || f.Topic != "t" || f.JoinRef != "7" || f.Ref != "" {
		t.Fatalf("wrote %+v, want phx_error with join_ref 7 and a null ref", f)
	}

	c.Deliver("t", message.ClientEvent{Topic: "t"})
	time.Sleep(50 * time.Millisecond)
	if got := len(w.written()); got != 1 {
		t.Fatalf("a dead process answered: %d frames", got)
	}
}

// TestJoinRepliesWithRenderedTree checks the join reply is compatible with the
// Phoenix protocol.
func TestJoinRepliesWithRenderedTree(t *testing.T) {
	w := &sink{}
	p := &page{tree: tree.New([]string{"<h1>hi</h1>"})}
	b := native.New(registry("p", p))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", JoinRef: "4", Ref: "4", PageID: "p", URL: "http://x/hello"})
	waitFor(t, "the join reply", func() bool { return len(w.written()) == 1 })
	f := w.written()[0]
	body := string(f.Payload)
	if f.Event != "phx_reply" || f.JoinRef != "4" || f.Ref != "4" {
		t.Fatalf("reply envelope wrong: %+v", f)
	}
	for _, want := range []string{`"rendered"`, `<h1>hi</h1>`, `"liveview_version":"1.2.8"`, `"status":"ok"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("payload %s misses %s", body, want)
		}
	}
	if p.joins() != 1 || p.urls[0] != "http://x/hello" {
		t.Fatalf("page joined %d times with %v", p.joins(), p.urls)
	}
}

// TestSpawnReplacesTheProcessOnRejoin checks a rejoin gets a fresh process.
func TestSpawnReplacesTheProcessOnRejoin(t *testing.T) {
	p1, p2 := &page{}, &page{}
	w := &sink{}
	b := native.New(registry("p", p1, p2))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the first join", func() bool { return p1.joins() == 1 })
	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the second join", func() bool { return p2.joins() == 1 })

	if p1.joins() != 1 {
		t.Fatalf("the replaced process's page joined %d times", p1.joins())
	}
	waitFor(t, "both replies", func() bool { return len(w.written()) == 2 })
}

// TestDeliverToUnknownTopicDrops checks events racing a leave just drop.
func TestDeliverToUnknownTopicDrops(t *testing.T) {
	b := native.New(registry("p"))
	defer b.Close()
	c := b.NewConn(&sink{})
	defer c.Close()

	c.Deliver("nowhere", message.ClientEvent{Topic: "nowhere"})
}

// TestSpawnUnknownPageCreatesNothing checks an unknown page id doesn't spawn anything.
func TestSpawnUnknownPageCreatesNothing(t *testing.T) {
	w := &sink{}
	b := native.New(registry("p", &page{}))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "missing"})
	c.Deliver("t", message.ClientEvent{Topic: "t"})
	time.Sleep(50 * time.Millisecond)
	if got := len(w.written()); got != 0 {
		t.Fatalf("%d frames for an unknown page", got)
	}
}

// TestWriteErrorStopsTheWorker checks work stops when the connection dies.
func TestWriteErrorStopsTheWorker(t *testing.T) {
	p := &page{}
	w := &sink{err: errWriteFailed}
	b := native.New(registry("p", p))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the join handled", func() bool { return p.joins() == 1 })

	c.Deliver("t", message.ClientEvent{Topic: "t"})
	time.Sleep(50 * time.Millisecond)
	if got := len(w.written()); got != 0 {
		t.Fatalf("%d frames written through a failing writer", got)
	}
}

var errWriteFailed = errFixed("write failed")

type errFixed string

func (e errFixed) Error() string { return string(e) }

// TestFullMailboxDropsRatherThanBlocks checks a flooded process cannot block the
// connection.
func TestFullMailboxDropsRatherThanBlocks(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	w := &sink{}
	b := native.New(registry("p", p))
	defer b.Close()
	c := b.NewConn(w)
	defer c.Close()

	c.Spawn(message.Join{Topic: "t", PageID: "p"})
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	done := make(chan struct{})
	go func() {
		for i := range 80 {
			c.Deliver("t", message.ClientEvent{Topic: "t", Ref: strconv.Itoa(i)})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Deliver blocked on a full mailbox")
	}
	close(p.gate)
	waitFor(t, "the buffered replies", func() bool { return len(w.written()) == 65 })
	time.Sleep(50 * time.Millisecond)
	if got := len(w.written()); got != 65 {
		t.Fatalf("%d frames, want the join reply plus a full mailbox of 64", got)
	}
}

// TestNewRefusesANilBoot checks a wiring mistake fails at construction.
func TestNewRefusesANilBoot(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New accepted a nil boot function")
		}
	}()
	native.New(nil)
}
