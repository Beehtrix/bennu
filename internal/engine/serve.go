// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/native"
	"github.com/bilus/bennu/internal/safe"
	"github.com/bilus/bennu/internal/token"
	"github.com/bilus/bennu/internal/wire"
)

// socket reads messages through the same method as gorilla's connection.
// A *websocket.Conn satisfies this interface.
type socket interface {
	ReadMessage() (int, []byte, error)
}

// Serve runs the views on one connection, reading from in and writing each
// frame to out in one Write. Supply a concurrency-safe out: the loop and
// reply pump write concurrently without an engine lock. Cancellation,
// malformed frame JSON, and read or write errors end Serve. Recovery confines
// a panic during frame handling to its topic and an encoding failure to its
// view. A panic outside that recovery in the loop, reader or reply pump
// returns an internal error. On return, all native connection processes end.
// The caller must close the client connection afterwards to release any
// pending read.
func (e *Engine) Serve(ctx context.Context, in socket, out io.Writer) error {
	return safe.Run(func() error { return e.serve(ctx, in, out) })
}

// serve handles incoming frames and waits for cancellation or an error.
// It starts the reader and reply pump through safe.Go.
func (e *Engine) serve(ctx context.Context, in socket, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	procs := native.NewConn(e.encodeReply)
	defer procs.Close()
	written := safe.Go(func() error { return writeReplies(out, procs.Replies()) })
	reads := make(chan []byte)
	readDone := safe.Go(func() error { return readAll(in, reads, ctx.Done()) })
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-written:
			return err
		case err := <-readDone:
			return err
		case data := <-reads:
			var f wire.Frame
			if err := json.Unmarshal(data, &f); err != nil {
				return fmt.Errorf("bad frame: %w", err)
			}
			if err := e.serveFrame(procs, out, f); err != nil {
				return err
			}
		}
	}
}

// readAll sends message data to reads and returns the first read error.
// Closing done stops a pending send. It does not interrupt a read.
func readAll(in socket, reads chan<- []byte, done <-chan struct{}) error {
	for {
		_, data, err := in.ReadMessage()
		if err != nil {
			return err
		}
		select {
		case reads <- data:
		case <-done:
			return nil
		}
	}
}

// serveFrame recovers panics from handleFrame and crashes f's topic.
// Returned errors propagate to Serve and end the connection.
func (e *Engine) serveFrame(procs *native.Conn[[][]byte], out io.Writer, f wire.Frame) error {
	err := safe.Run(func() error { return e.handleFrame(procs, out, f) })
	var panicked *safe.PanicError
	if errors.As(err, &panicked) {
		log.Printf("frame on %s: %v", f.Topic, err)
		return e.crashTopic(procs, out, f, interpreter.PhaseInternal, err)
	}
	return err
}

// handleFrame routes a parsed frame to view processes or replies through
// writeFrame. It sends empty replies for heartbeats and leaves, and an error
// reply with reason "stale" for a rejected join.
// A payload decoding failure crashes the view through crashTopic. A failed
// write returns an error to Serve.
func (e *Engine) handleFrame(procs *native.Conn[[][]byte], out io.Writer, f wire.Frame) error {
	empty := json.RawMessage(`{}`)
	switch {
	case f.Event == "phx_join":
		claims, clientURL, err := joinClaims(e.signer, f.Payload)
		if err == nil {
			err = e.spawnJoin(procs, f, claims, clientURL)
		}
		if err != nil {
			// Reloading gives the client tokens signed by this server.
			// The stale reply triggers that reload without exposing
			// the verification error.
			log.Println("join:", err)
			return writeFrame(out, wire.ErrorReply(f, "stale"))
		}
		return nil
	case f.Topic == "phoenix":
		return writeFrame(out, wire.Reply(f, empty))
	case f.Event == "phx_leave":
		procs.CloseSession(f.Topic)
		return writeFrame(out, wire.Reply(f, empty))
	default:
		m, err := messageOf(f)
		if err != nil {
			log.Printf("event on %s: %v", f.Topic, err)
			return e.crashTopic(procs, out, f, interpreter.PhaseClientEvent, err)
		}
		procs.Deliver(m)
		return nil
	}
}

// crashTopic sends f's process a Failure with phase and err, so its normal
// crash path replies phx_error and notifies its monitors. For a join or a
// failed delivery, crashTopic closes the topic and writes the reply itself.
// That direct reply produces no monitor report.
func (e *Engine) crashTopic(procs *native.Conn[[][]byte], out io.Writer, f wire.Frame, phase string, err error) error {
	if f.Event != "phx_join" && procs.Deliver(message.NewMessage(f.Topic, f.JoinRef, f.Ref, event.NewFailure(phase, err))) {
		return nil
	}
	procs.CloseSession(f.Topic)
	if f.Event == "phx_join" {
		phase = interpreter.PhaseJoin
	}
	reply := message.NewReply(f.Topic, f.JoinRef, f.Ref, []effect.Effect{effect.NewCrashOf(phase, err)})
	frames, err := framesOf(reply, e.suppressJoinCrash(f.Topic))
	if err != nil {
		return err
	}
	for _, frame := range frames {
		if err := writeFrame(out, frame); err != nil {
			return err
		}
	}
	return nil
}

// writeFrame encodes f, then calls out.Write once without taking a lock.
func writeFrame(out io.Writer, f wire.Frame) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return err
}

// encodeReply translates and marshals each frame for one Write. The view's
// worker calls it under recovery so an encoding panic crashes only that view.
func (e *Engine) encodeReply(r message.Reply) ([][]byte, error) {
	frames, err := framesOf(r, e.suppressJoinCrash(r.Topic))
	if err != nil {
		return nil, fmt.Errorf("reply on %s: %w", r.Topic, err)
	}
	encoded := make([][]byte, 0, len(frames))
	for _, f := range frames {
		data, err := json.Marshal(f)
		if err != nil {
			return nil, err
		}
		encoded = append(encoded, data)
	}
	return encoded, nil
}

// writeReplies writes frames already encoded by workers, one Write per
// frame. It ends when replies closes or returns the first write error.
func writeReplies(out io.Writer, replies <-chan [][]byte) error {
	for frames := range replies {
		for _, data := range frames {
			if _, err := out.Write(data); err != nil {
				return err
			}
		}
	}
	return nil
}

// joinClaims verifies the session and optional static tokens in a join.
// It returns their claims and the client's still-unverified URL.
func joinClaims(
	signer token.Signer,
	payload []byte,
) (
	sessionToken,
	string,
	error,
) {
	var body struct {
		Session string `json:"session"`
		Static  string `json:"static"`
		URL     string `json:"url"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return sessionToken{}, "", fmt.Errorf("join payload: %w", err)
	}
	var claims sessionToken
	if err := signer.Verify(body.Session, &claims); err != nil {
		return sessionToken{}, "", fmt.Errorf("session token: %w", err)
	}
	if body.Static != "" {
		var static staticToken
		if err := signer.Verify(body.Static, &static); err != nil {
			return sessionToken{}, "", fmt.Errorf("static token: %w", err)
		}
		if static.View != claims.View {
			return sessionToken{}, "", errors.New("static token: another view's")
		}
	}
	return claims, body.URL, nil
}

// spawnJoin validates the topic against viewID of the verified view,
// then boots and spawns its interpreter with the view's monitors.
func (e *Engine) spawnJoin(procs *native.Conn[[][]byte], f wire.Frame, claims sessionToken, clientURL string) error {
	join := message.NewEnvelope(f.Topic, f.JoinRef, f.Ref, event.Join{
		View: claims.View, URL: claims.URL, ClientURL: clientURL, Session: claims.Session,
	})
	// Bind the topic to the signed view name through the same ID
	// that identifies the dead render's container.
	if f.Topic != topicOf(claims.View) {
		return fmt.Errorf("topic %s is not the token's view", f.Topic)
	}
	v, err := e.BootView(claims.View)
	if err != nil {
		return err
	}

	procs.Spawn(v, join, e.viewMonitors(claims.View)...)
	return nil
}
