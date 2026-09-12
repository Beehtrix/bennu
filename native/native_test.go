// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package native_test

import (
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/native"
	"github.com/bilus/live-templ/tree"
)

// page is a scripted interpreter.Page: it records its joins and the Ctx
// of the last one, and it can block, panic, fail, return a chosen tree,
// or hold a handler until its Ctx ends.
type page struct {
	mu      sync.Mutex
	urls    []string
	lv      interpreter.Ctx
	inUse   atomic.Int32
	gate    chan struct{} // non-nil: Mount waits until closed
	panics  bool
	err     error
	tree    *tree.Tree
	wait    bool          // HandleEvent blocks until the Ctx ends
	entered chan struct{} // HandleEvent sends on it when it starts
}

func (p *page) Mount(lv interpreter.Ctx) (any, error) {
	p.inUse.Add(1)
	defer p.inUse.Add(-1)
	if p.gate != nil {
		<-p.gate
	}
	if p.panics {
		panic("scripted page panic")
	}
	p.mu.Lock()
	p.urls = append(p.urls, lv.URL.String())
	p.lv = lv
	p.mu.Unlock()
	if p.err != nil {
		return nil, p.err
	}
	return p, nil
}

func (p *page) View(interpreter.Ctx, any) (*tree.Tree, error) {
	t := p.tree
	if t == nil {
		t = tree.New([]string{"<p>x</p>"})
	}
	return t, nil
}

func (p *page) HandleEvent(lv interpreter.Ctx, state any, _ interpreter.ClientEvent) (any, error) {
	if p.entered != nil {
		select {
		case p.entered <- struct{}{}:
		default:
		}
	}
	if p.wait {
		<-lv.Done()
	}
	return state, nil
}

func (p *page) joins() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.urls)
}

// mountCtx is the Ctx the last mount received.
func (p *page) mountCtx() interpreter.Ctx {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lv
}

// joinOf addresses a join the way the socket does.
func joinOf(topic, joinRef, ref string, j interpreter.Join) message.Message {
	return message.NewMessage(topic, joinRef, ref, j)
}

// eventOf addresses a client event on topic, without refs.
func eventOf(topic, name string) message.Message {
	return message.NewMessage(topic, "", "", interpreter.ClientEvent{Name: name})
}

// registry builds a boot function over a map, handing out one interpreter
// per boot call so a rejoin gets a fresh one.
func registry(id string, ps ...*page) native.BootFn {
	var mu sync.Mutex
	q := ps
	return func(got string) (*interpreter.Interpreter, error) {
		mu.Lock()
		defer mu.Unlock()
		if got != id || len(q) == 0 {
			return nil, errors.New("unknown page")
		}
		p := q[0]
		if len(q) > 1 {
			q = q[1:]
		}
		return interpreter.New(p), nil
	}
}

// inbox collects a connection's replies as they arrive.
type inbox struct {
	mu      sync.Mutex
	replies []message.Reply
}

// collect drains the connection's replies into an inbox, as the socket's
// side does.
func collect(c *native.Conn) *inbox {
	in := &inbox{}
	go func() {
		for r := range c.Replies() {
			in.mu.Lock()
			in.replies = append(in.replies, r)
			in.mu.Unlock()
		}
	}()
	return in
}

func (in *inbox) got() []message.Reply {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]message.Reply(nil), in.replies...)
}

func newConn(t *testing.T, boot native.BootFn) (*native.Conn, *inbox) {
	t.Helper()
	c, err := native.NewConn(boot)
	if err != nil {
		t.Fatal(err)
	}
	return c, collect(c)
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
	c, in := newConn(t, registry("p", &page{}))
	defer c.Close()

	c.Spawn(joinOf("t", "1", "1", interpreter.Join{PageID: "p"}))
	const n = 50
	for i := range n {
		c.Deliver(message.NewMessage("t", "1", strconv.Itoa(100+i), interpreter.ClientEvent{Name: "e"}))
	}

	waitFor(t, "all replies", func() bool { return len(in.got()) == n+1 })
	got := in.got()
	if _, ok := got[0].Effects[0].(interpreter.Render); !ok || got[0].Ref != "1" {
		t.Fatalf("first reply is not the join's: %+v", got[0])
	}
	for i, r := range got[1:] {
		if _, ok := r.Effects[0].(interpreter.Morph); !ok || r.Ref != strconv.Itoa(100+i) {
			t.Fatalf("reply %d out of order: %+v", i, r)
		}
	}
}

// TestDeliverDoesNotWaitForHandle checks a slow mount cannot stall the
// connection.
func TestDeliverDoesNotWaitForHandle(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	c, _ := newConn(t, registry("p", p))
	defer c.Close()

	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	returned := make(chan struct{})
	go func() {
		c.Deliver(eventOf("t", ""))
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
	c, in := newConn(t, registry("p", &page{}))
	defer c.Close()

	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })

	c.CloseSession("t")
	c.Deliver(eventOf("t", ""))
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 1 {
		t.Fatalf("%d replies, want the join's alone", got)
	}
}

// TestCloseIsIdempotent checks calling Close multiple time is acceptable.
func TestCloseIsIdempotent(t *testing.T) {
	c, _ := newConn(t, registry("p"))

	c.Close()
	c.Close()
}

// TestCloseEndsTheReplies checks Close closes the outbox once the processes
// have stopped, so the socket's side sees the end of the replies.
func TestCloseEndsTheReplies(t *testing.T) {
	c, err := native.NewConn(registry("p", &page{}))
	if err != nil {
		t.Fatal(err)
	}
	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	c.Close()

	ended := make(chan struct{})
	go func() {
		for range c.Replies() {
		}
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("Close left the replies open")
	}
}

// TestCrashedMountRepliesWithACrashAndGoesDead checks a crash tells the client
// to rejoin, and nothing replies after it.
func TestCrashedMountRepliesWithACrashAndGoesDead(t *testing.T) {
	c, in := newConn(t, registry("p", &page{panics: true}))
	defer c.Close()

	c.Spawn(joinOf("t", "7", "7", interpreter.Join{PageID: "p"}))
	waitFor(t, "the crash", func() bool { return len(in.got()) == 1 })
	r := in.got()[0]
	if _, ok := r.Effects[0].(interpreter.Crash); !ok || r.Topic != "t" || r.JoinRef != "7" {
		t.Fatalf("replied %+v, want a crash on t with join ref 7", r)
	}

	c.Deliver(eventOf("t", ""))
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 1 {
		t.Fatalf("a dead process replied: %d replies", got)
	}
}

// TestJoinRepliesWithTheRenderedTree checks the join's reply carries the
// page's tree with the join's ids.
func TestJoinRepliesWithTheRenderedTree(t *testing.T) {
	p := &page{tree: tree.New([]string{"<h1>hi</h1>"})}
	c, in := newConn(t, registry("p", p))
	defer c.Close()

	c.Spawn(joinOf("t", "4", "4", interpreter.Join{PageID: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })
	r := in.got()[0]
	rendered, ok := r.Effects[0].(interpreter.Render)
	if !ok || r.JoinRef != "4" || r.Ref != "4" {
		t.Fatalf("replied %+v, want the rendered tree under join ref 4 and ref 4", r)
	}
	if got := string(rendered.Tree.MarshalHTML()); got != "<h1>hi</h1>" {
		t.Fatalf("rendered %q", got)
	}
	if p.joins() != 1 || p.urls[0] != "http://x/hello" {
		t.Fatalf("page joined %d times with %v", p.joins(), p.urls)
	}
}

// TestLeaveUnblocksAHandler checks a leave reaches a handler still running:
// the handler waits on its Ctx, the leave ends the Ctx, and the handler's
// reply comes out.
func TestLeaveUnblocksAHandler(t *testing.T) {
	p := &page{wait: true, entered: make(chan struct{}, 1)}
	c, in := newConn(t, registry("p", p))
	defer c.Close()

	c.Spawn(joinOf("t", "4", "4", interpreter.Join{PageID: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })
	c.Deliver(message.NewMessage("t", "4", "5", interpreter.ClientEvent{Name: "x"}))
	<-p.entered
	if p.mountCtx().Err() != nil {
		t.Fatal("the Ctx ended before the leave")
	}
	c.CloseSession("t")
	waitFor(t, "the handler to return", func() bool { return len(in.got()) == 2 })
}

// TestCloseUnblocksAHandler checks connection teardown does the same.
func TestCloseUnblocksAHandler(t *testing.T) {
	p := &page{wait: true, entered: make(chan struct{}, 1)}
	c, in := newConn(t, registry("p", p))

	c.Spawn(joinOf("t", "4", "4", interpreter.Join{PageID: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })
	c.Deliver(message.NewMessage("t", "4", "5", interpreter.ClientEvent{Name: "x"}))
	<-p.entered
	c.Close()
	waitFor(t, "the handler to return", func() bool { return len(in.got()) == 2 })
}

// TestSpawnReplacesTheProcessOnRejoin checks a rejoin gets a fresh process.
func TestSpawnReplacesTheProcessOnRejoin(t *testing.T) {
	p1, p2 := &page{}, &page{}
	c, in := newConn(t, registry("p", p1, p2))
	defer c.Close()

	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	waitFor(t, "the first join", func() bool { return p1.joins() == 1 })
	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	waitFor(t, "the second join", func() bool { return p2.joins() == 1 })

	if p1.joins() != 1 {
		t.Fatalf("the replaced process's page joined %d times", p1.joins())
	}
	waitFor(t, "both replies", func() bool { return len(in.got()) == 2 })
}

// TestDeliverToUnknownTopicDrops checks events racing a leave just drop.
func TestDeliverToUnknownTopicDrops(t *testing.T) {
	c, _ := newConn(t, registry("p"))
	defer c.Close()

	c.Deliver(eventOf("nowhere", ""))
}

// TestSpawnUnknownPageCreatesNothing checks an unknown page id doesn't spawn anything.
func TestSpawnUnknownPageCreatesNothing(t *testing.T) {
	c, in := newConn(t, registry("p", &page{}))
	defer c.Close()

	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "missing"}))
	c.Deliver(eventOf("t", ""))
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 0 {
		t.Fatalf("%d replies for an unknown page", got)
	}
}

// TestFullMailboxDropsRatherThanBlocks checks a flooded process cannot block the
// connection.
func TestFullMailboxDropsRatherThanBlocks(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	c, in := newConn(t, registry("p", p))
	defer c.Close()

	c.Spawn(joinOf("t", "", "", interpreter.Join{PageID: "p"}))
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	done := make(chan struct{})
	go func() {
		for i := range 80 {
			c.Deliver(message.NewMessage("t", "", strconv.Itoa(i), interpreter.ClientEvent{Name: "e"}))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Deliver blocked on a full mailbox")
	}
	close(p.gate)
	waitFor(t, "the buffered replies", func() bool { return len(in.got()) == 65 })
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 65 {
		t.Fatalf("%d replies, want the join's plus a full mailbox of 64", got)
	}
}

// TestNewConnRejectsANilBoot checks a wiring mistake fails at construction.
func TestNewConnRejectsANilBoot(t *testing.T) {
	if _, err := native.NewConn(nil); err == nil {
		t.Fatal("NewConn accepted a nil boot function")
	}
}
