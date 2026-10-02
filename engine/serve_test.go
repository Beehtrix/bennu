// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/engine"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/token"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// hello supplies the fixed paragraph for the join test.
type hello struct{}

func (hello) Mount(interpreter.Ctx) (any, error) { return struct{}{}, nil }

func (hello) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	return tree.New([]string{"<p>hello</p>"}), nil
}

func (hello) HandleClientEvent(_ interpreter.Ctx, state any, _ component.Event) (any, error) {
	return state, nil
}

func (hello) HandleServerEvent(_ interpreter.Ctx, state any, _ interpreter.ServerEvent) (any, error) {
	return state, nil
}

// newEngine registers hello with a signer for the tests.
func newEngine() *engine.Engine {
	e := engine.New(token.Signer{Secret: []byte("test secret"), MaxAge: time.Hour})
	e.RegisterView("/hello", hello{})
	return e
}

// fakeSocket reads test messages from in. Closing the channel makes
// ReadMessage return io.EOF.
type fakeSocket struct {
	in chan []byte
}

func newFakeSocket() fakeSocket { return fakeSocket{in: make(chan []byte)} }

func (s fakeSocket) ReadMessage() (int, []byte, error) {
	data, ok := <-s.in
	if !ok {
		return 0, nil, io.EOF
	}
	return 1, data, nil
}

// frameSink makes each written frame available to the test.
type frameSink struct {
	frames chan wire.Frame
}

func newFrameSink() frameSink { return frameSink{frames: make(chan wire.Frame, 8)} }

func (s frameSink) Write(p []byte) (int, error) {
	var f wire.Frame
	if err := json.Unmarshal(p, &f); err != nil {
		return 0, err
	}
	s.frames <- f
	return len(p), nil
}

// next waits for a frame and fails after one second.
func (s frameSink) next(t *testing.T) wire.Frame {
	t.Helper()
	select {
	case f := <-s.frames:
		return f
	case <-time.After(time.Second):
		t.Fatal("no frame written")
		return wire.Frame{}
	}
}

func TestServeRepliesToAJoin(t *testing.T) {
	e := newEngine()
	sock, sink := newFakeSocket(), newFrameSink()
	served := make(chan error, 1)
	go func() { served <- e.Serve(t.Context(), sock, sink) }()

	const url = "http://example.com/hello"
	session, static, err := e.SignView("/hello", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{"session": session, "static": static, "url": url})
	if err != nil {
		t.Fatal(err)
	}
	sock.in <- fmt.Appendf(nil, `["1","1","lv:%s","phx_join",%s]`, engine.ViewID("/hello"), payload)

	reply := sink.next(t)
	if reply.Event != "phx_reply" || !strings.Contains(string(reply.Payload), `"rendered"`) {
		t.Fatalf("reply = %s %s, want a phx_reply with the rendered tree", reply.Event, reply.Payload)
	}
	close(sock.in)
	if err := <-served; !errors.Is(err, io.EOF) {
		t.Fatalf("Serve = %v, want io.EOF", err)
	}
}

func TestServeReturnsWhenCtxEnds(t *testing.T) {
	sock := newFakeSocket()
	defer close(sock.in) // releases the pending read after Serve returns
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- newEngine().Serve(ctx, sock, newFrameSink()) }()
	cancel()
	if err := <-served; !errors.Is(err, context.Canceled) {
		t.Fatalf("Serve = %v, want context.Canceled", err)
	}
}

// broken sets a slot to nil through Dyns to make the encoder panic.
type broken struct{ hello }

func (broken) Render(interpreter.Ctx, any) (*tree.Tree, error) {
	t := tree.New([]string{"<p>", "</p>"})
	t.Dyns[0] = nil
	return t, nil
}

// TestAPanicWhileEncodingCrashesItsView requires phx_error for the view
// whose reply panics during encoding, then a heartbeat reply to prove the
// connection continues serving until the socket closes.
func TestAPanicWhileEncodingCrashesItsView(t *testing.T) {
	e := newEngine()
	e.RegisterView("/broken", broken{})
	sock, sink := newFakeSocket(), newFrameSink()
	served := make(chan error, 1)
	go func() { served <- e.Serve(t.Context(), sock, sink) }()

	const url = "http://example.com/broken"
	session, static, err := e.SignView("/broken", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{"session": session, "static": static, "url": url})
	if err != nil {
		t.Fatal(err)
	}
	sock.in <- fmt.Appendf(nil, `["1","1","lv:%s","phx_join",%s]`, engine.ViewID("/broken"), payload)

	if f := sink.next(t); f.Event != "phx_error" || f.Topic != "lv:"+engine.ViewID("/broken") {
		t.Fatalf("the join answered %s on %s, want phx_error on the view's topic", f.Event, f.Topic)
	}
	sock.in <- []byte(`["2","2","phoenix","heartbeat",{}]`)
	if f := sink.next(t); f.Event != "phx_reply" || f.Topic != "phoenix" {
		t.Fatalf("the heartbeat answered %s on %s, want its reply", f.Event, f.Topic)
	}
	close(sock.in)
	if err := <-served; !errors.Is(err, io.EOF) {
		t.Fatalf("Serve = %v, want io.EOF", err)
	}
}

// panicSocket makes every ReadMessage call panic.
type panicSocket struct{}

func (panicSocket) ReadMessage() (int, []byte, error) { panic("read failed") }

func TestServeEndsOnAPanicWhileReading(t *testing.T) {
	served := make(chan error, 1)
	go func() { served <- newEngine().Serve(t.Context(), panicSocket{}, newFrameSink()) }()
	wantInternalError(t, served)
}

// wantInternalError checks that Serve returns an internal error within a second.
func wantInternalError(t *testing.T, served <-chan error) {
	t.Helper()
	select {
	case err := <-served:
		if err == nil || !strings.Contains(err.Error(), "internal error") {
			t.Fatalf("Serve = %v, want an internal error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve did not return")
	}
}

// panicWriter makes every Write call panic.
type panicWriter struct{}

func (panicWriter) Write([]byte) (int, error) { panic("write failed") }

func TestServeEndsOnAPanicInItsLoop(t *testing.T) {
	sock := newFakeSocket()
	defer close(sock.in) // let the pending read finish after Serve returns
	served := make(chan error, 1)
	go func() { served <- newEngine().Serve(t.Context(), sock, panicWriter{}) }()
	sock.in <- []byte(`["1","1","phoenix","heartbeat",{}]`)
	wantInternalError(t, served)
}

// panicOnce fails the first Write with a panic, then writes to sink.
type panicOnce struct {
	sink     frameSink
	panicked atomic.Bool
}

func (w *panicOnce) Write(p []byte) (int, error) {
	if w.panicked.CompareAndSwap(false, true) {
		panic("write failed once")
	}
	return w.sink.Write(p)
}

// TestServeRecoversAPanicWhileHandlingAFrame requires a topic error after
// one write panics, then a reply to the next heartbeat on the same connection.
// Closing the socket must end Serve with io.EOF.
func TestServeRecoversAPanicWhileHandlingAFrame(t *testing.T) {
	sock, sink := newFakeSocket(), newFrameSink()
	served := make(chan error, 1)
	go func() { served <- newEngine().Serve(t.Context(), sock, &panicOnce{sink: sink}) }()
	sock.in <- []byte(`["1","1","phoenix","heartbeat",{}]`)
	if f := sink.next(t); f.Event != "phx_error" || f.Topic != "phoenix" {
		t.Fatalf("the panicked frame got %s on %s, want phx_error on its topic", f.Event, f.Topic)
	}
	sock.in <- []byte(`["2","2","phoenix","heartbeat",{}]`)
	if f := sink.next(t); f.Event != "phx_reply" || f.Ref != "2" {
		t.Fatalf("the second heartbeat got %s with ref %s, want its reply", f.Event, f.Ref)
	}
	close(sock.in)
	if err := <-served; !errors.Is(err, io.EOF) {
		t.Fatalf("Serve = %v, want io.EOF", err)
	}
}
