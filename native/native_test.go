// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package native_test

import (
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/native"
	"github.com/bilus/live-templ/tree"
)

// page is a configurable test view that records mounts and their context.
// It can block or fail a mount, return a supplied tree, or wait for
// context cancellation in a client event handler.
type page struct {
	mu      sync.Mutex
	urls    []string
	lv      interpreter.Ctx
	inUse   atomic.Int32
	gate    chan struct{} // non-nil: Mount waits until closed
	panics  bool
	warns   bool // Mount warns once
	err     error
	tree    *tree.Tree
	wait    bool                         // wait for context cancellation in HandleClientEvent
	entered chan struct{}                // signal entry to HandleClientEvent
	infos   chan interpreter.ServerEvent // receive forwarded server events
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
	if p.warns {
		lv.Warn("scripted page warning")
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

func (p *page) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	t := p.tree
	if t == nil {
		t = tree.New([]string{"<p>x</p>"})
	}
	return t, nil
}

func (p *page) HandleClientEvent(lv interpreter.Ctx, state any, _ interpreter.Event) (any, error) {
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

func (p *page) HandleServerEvent(_ interpreter.Ctx, state any, e interpreter.ServerEvent) (any, error) {
	if p.infos != nil {
		p.infos <- e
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
func eventOf(topic string) message.Message {
	return message.NewMessage(topic, "", "", interpreter.Event{})
}

// inbox collects a connection's replies as they arrive.
type inbox struct {
	mu      sync.Mutex
	replies []message.Reply
}

// collect drains the connection's replies into an inbox, as the socket's
// side does.
func collect(c *native.Conn[message.Reply]) *inbox {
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

// keepReply preserves the reply so tests can inspect its effects.
func keepReply(r message.Reply) (message.Reply, error) { return r, nil }

func newConn(t *testing.T) (*native.Conn[message.Reply], *inbox) {
	t.Helper()
	c := native.NewConn(keepReply)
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

// TestOneProcessRepliesInDeliveryOrder checks ordered replies from one
// process, with the join reply before every event reply.
func TestOneProcessRepliesInDeliveryOrder(t *testing.T) {
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(&page{}), joinOf("t", "1", "1", interpreter.Join{View: "p"}))
	const n = 50
	for i := range n {
		c.Deliver(message.NewMessage("t", "1", strconv.Itoa(100+i), interpreter.Event{}))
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

// TestDeliverDoesNotWaitForHandle checks that message delivery returns
// while the mount callback is blocked.
func TestDeliverDoesNotWaitForHandle(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	c, _ := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(p), joinOf("t", "", "", interpreter.Join{View: "p"}))
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	returned := make(chan struct{})
	go func() {
		c.Deliver(eventOf("t"))
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("Deliver blocked while Handle was running")
	}
	close(p.gate)
}

// TestDeliverAfterCloseSessionDrops checks that delivery after leave produces no reply.
func TestDeliverAfterCloseSessionDrops(t *testing.T) {
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(&page{}), joinOf("t", "", "", interpreter.Join{View: "p"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })

	c.CloseSession("t")
	c.Deliver(eventOf("t"))
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 1 {
		t.Fatalf("%d replies, want the join's alone", got)
	}
}

// TestCloseIsIdempotent checks that repeated Close calls complete safely.
func TestCloseIsIdempotent(t *testing.T) {
	c, _ := newConn(t)

	c.Close()
	c.Close()
}

// TestCloseEndsTheReplies checks that closing a connection eventually
// closes the reply channel after its workers stop.
func TestCloseEndsTheReplies(t *testing.T) {
	c := native.NewConn(keepReply)
	c.Spawn(interpreter.New(&page{}), joinOf("t", "", "", interpreter.Join{View: "p"}))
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

// TestCrashedMountRepliesWithACrashAndGoesDead checks that a mount panic
// returns a Crash effect and prevents replies to later events.
func TestCrashedMountRepliesWithACrashAndGoesDead(t *testing.T) {
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(&page{panics: true}), joinOf("t", "7", "7", interpreter.Join{View: "p"}))
	waitFor(t, "the crash", func() bool { return len(in.got()) == 1 })
	r := in.got()[0]
	if _, ok := r.Effects[0].(interpreter.Crash); !ok || r.Topic != "t" || r.JoinRef != "7" {
		t.Fatalf("replied %+v, want a crash on t with join ref 7", r)
	}

	c.Deliver(eventOf("t"))
	time.Sleep(50 * time.Millisecond)
	if got := len(in.got()); got != 1 {
		t.Fatalf("a dead process replied: %d replies", got)
	}
}

// TestAPanicInTheLoopCrashesTheProcess checks the topic and join ref of an
// internal crash. A nil interpreter makes Handle panic outside its recover.
// The connection stays open because closing it would close the nil
// interpreter.
func TestAPanicInTheLoopCrashesTheProcess(t *testing.T) {
	c, in := newConn(t)
	c.Spawn(nil, joinOf("t", "7", "7", interpreter.Join{View: "p"}))
	waitFor(t, "the crash", func() bool { return len(in.got()) == 1 })
	r := in.got()[0]
	crash, ok := r.Effects[0].(interpreter.Crash)
	if !ok || crash.Report.Phase != interpreter.PhaseInternal || r.Topic != "t" || r.JoinRef != "7" {
		t.Fatalf("replied %+v, want an internal crash on t with join ref 7", r)
	}
}

// TestJoinRepliesWithTheRenderedTree checks the rendered tree and the
// join's topic and reference values in the reply.
func TestJoinRepliesWithTheRenderedTree(t *testing.T) {
	p := &page{tree: tree.New([]string{"<h1>hi</h1>"})}
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(p), joinOf("t", "4", "4", interpreter.Join{View: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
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

// TestLeaveUnblocksAHandler checks that leave cancels the process context.
// A handler waiting on that context then returns, allowing the worker
// to produce its reply.
func TestLeaveUnblocksAHandler(t *testing.T) {
	p := &page{wait: true, entered: make(chan struct{}, 1)}
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(p), joinOf("t", "4", "4", interpreter.Join{View: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })
	c.Deliver(message.NewMessage("t", "4", "5", interpreter.Event{}))
	<-p.entered
	if p.mountCtx().Err() != nil {
		t.Fatal("the Ctx ended before the leave")
	}
	c.CloseSession("t")
	waitFor(t, "the handler to return", func() bool { return len(in.got()) == 2 })
}

// TestCloseUnblocksAHandler checks that connection closure releases a waiting handler.
func TestCloseUnblocksAHandler(t *testing.T) {
	p := &page{wait: true, entered: make(chan struct{}, 1)}
	c, in := newConn(t)

	c.Spawn(interpreter.New(p), joinOf("t", "4", "4", interpreter.Join{View: "p", URL: "http://x/hello", ClientURL: "http://x/hello"}))
	waitFor(t, "the join's reply", func() bool { return len(in.got()) == 1 })
	c.Deliver(message.NewMessage("t", "4", "5", interpreter.Event{}))
	<-p.entered
	c.Close()
	waitFor(t, "the handler to return", func() bool { return len(in.got()) == 2 })
}

// TestSpawnReplacesTheProcessOnRejoin checks that a rejoin mounts a fresh process.
func TestSpawnReplacesTheProcessOnRejoin(t *testing.T) {
	p1, p2 := &page{}, &page{}
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(p1), joinOf("t", "", "", interpreter.Join{View: "p"}))
	waitFor(t, "the first join", func() bool { return p1.joins() == 1 })
	c.Spawn(interpreter.New(p2), joinOf("t", "", "", interpreter.Join{View: "p"}))
	waitFor(t, "the second join", func() bool { return p2.joins() == 1 })

	if p1.joins() != 1 {
		t.Fatalf("the replaced process's page joined %d times", p1.joins())
	}
	waitFor(t, "both replies", func() bool { return len(in.got()) == 2 })
}

// TestDeliverToUnknownTopicDrops checks that an unregistered topic needs no receiver.
func TestDeliverToUnknownTopicDrops(t *testing.T) {
	c, _ := newConn(t)
	defer c.Close()

	if c.Deliver(eventOf("nowhere")) {
		t.Fatal("Deliver queued a message for an unknown topic")
	}
}

// TestMonitorGetsTheCrashReport checks that a monitor receives a Down
// payload containing the crashed process's report and source topic.
func TestMonitorGetsTheCrashReport(t *testing.T) {
	c, _ := newConn(t)
	defer c.Close()

	monitor := &page{infos: make(chan interpreter.ServerEvent, 1)}
	c.Spawn(interpreter.New(monitor), joinOf("m", "1", "1", interpreter.Join{View: "m"}))
	c.Spawn(interpreter.New(&page{panics: true}), joinOf("t", "2", "2", interpreter.Join{View: "p"}), "m")
	select {
	case e := <-monitor.infos:
		d, ok := e.Payload.(interpreter.Down)
		if !ok || e.From != "t" || d.Crash == nil || !strings.Contains(d.Crash.Message, "scripted page panic") {
			t.Fatalf("the monitor got %+v, want a down message with t's crash report", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the monitor got no down message")
	}
}

// TestMonitorGetsTheWarnings checks that a monitor receives a process's
// warnings as a Warnings payload from the process's topic.
func TestMonitorGetsTheWarnings(t *testing.T) {
	c, _ := newConn(t)
	defer c.Close()

	monitor := &page{infos: make(chan interpreter.ServerEvent, 1)}
	c.Spawn(interpreter.New(monitor), joinOf("m", "1", "1", interpreter.Join{View: "m"}))
	c.Spawn(interpreter.New(&page{warns: true}), joinOf("t", "2", "2", interpreter.Join{View: "p"}), "m")
	select {
	case e := <-monitor.infos:
		w, ok := e.Payload.(interpreter.Warnings)
		if !ok || e.From != "t" || len(w.List) != 1 || w.List[0].Message != "scripted page warning" {
			t.Fatalf("the monitor got %+v, want t's warning", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the monitor got no warnings")
	}
}

// TestAPanicWhileEncodingCrashesTheProcess requires an encoder panic to
// become the replying process's internal crash, replacing its reply in the
// outbox and reporting the failure to its monitor.
func TestAPanicWhileEncodingCrashesTheProcess(t *testing.T) {
	c := native.NewConn(func(r message.Reply) (message.Reply, error) {
		if _, ok := r.Effects[0].(interpreter.Render); ok && r.Topic == "t" {
			panic("encoder panic")
		}
		return r, nil
	})
	in := collect(c)
	defer c.Close()

	monitor := &page{infos: make(chan interpreter.ServerEvent, 1)}
	c.Spawn(interpreter.New(monitor), joinOf("m", "1", "1", interpreter.Join{View: "m"}))
	c.Spawn(interpreter.New(&page{}), joinOf("t", "2", "2", interpreter.Join{View: "p"}), "m")
	select {
	case e := <-monitor.infos:
		d, ok := e.Payload.(interpreter.Down)
		if !ok || e.From != "t" || d.Crash == nil || d.Crash.Phase != interpreter.PhaseInternal ||
			!strings.Contains(d.Crash.Message, "encoder panic") {
			t.Fatalf("the monitor got %+v, want t's internal crash", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the monitor got no down message")
	}
	waitFor(t, "t's crash reply", func() bool {
		for _, r := range in.got() {
			if crash, ok := r.Effects[0].(interpreter.Crash); ok && r.Topic == "t" && crash.Report.Phase == interpreter.PhaseInternal {
				return true
			}
		}
		return false
	})
}

// TestFullMailboxDropsRatherThanBlocks checks that excess messages are
// dropped without blocking delivery to a stalled process.
func TestFullMailboxDropsRatherThanBlocks(t *testing.T) {
	p := &page{gate: make(chan struct{})}
	c, in := newConn(t)
	defer c.Close()

	c.Spawn(interpreter.New(p), joinOf("t", "", "", interpreter.Join{View: "p"}))
	waitFor(t, "the join to start", func() bool { return p.inUse.Load() == 1 })

	done := make(chan struct{})
	go func() {
		for i := range 80 {
			c.Deliver(message.NewMessage("t", "", strconv.Itoa(i), interpreter.Event{}))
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
