// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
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
