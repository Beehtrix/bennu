// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/a-h/templ"
	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/native"
	"github.com/bilus/live-templ/token"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// upgrader turns a request into a WebSocket connection.
var upgrader websocket.Upgrader

// Socket returns the live WebSocket route and its handler.
// Register both with mux.Handle(app.Socket()).
func (app App) Socket() (string, http.Handler) {
	return "GET /live/websocket", http.HandlerFunc(app.serveSocket)
}

// serveSocket accepts a WebSocket connection and dispatches incoming
// frames to the appropriate process or protocol reply.
func (app App) serveSocket(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("vsn") != "2.0.0" {
		http.Error(w, "unsupported vsn", http.StatusBadRequest)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	sock := &wsWriter{conn: conn}
	procs := app.engine.NewConn()
	defer procs.Close()
	go writeReplies(sock, procs.Replies())
	empty := json.RawMessage(`{}`)
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var f wire.Frame
		if err := json.Unmarshal(data, &f); err != nil {
			log.Printf("bad frame: %v", err)
			return
		}
		switch {
		case f.Event == "phx_join":
			claims, clientURL, err := joinClaims(app.signer, f.Payload)
			if err == nil {
				err = app.spawnJoin(procs, f, claims, clientURL)
			}
			if err != nil {
				// Reject this join without closing the connection.
				// The empty reply does not expose the verification error.
				log.Println("join:", err)
				if err := sock.WriteFrame(wire.Reply(f, empty)); err != nil {
					return
				}
			}
		case f.Topic == "phoenix":
		if err := sock.WriteFrame(wire.Reply(f, empty)); err != nil {
		        return
		}
	
		case f.Event == "phx_leave":
			procs.CloseSession(f.Topic)
			if err := sock.WriteFrame(wire.Reply(f, empty)); err != nil {
				return
			}
	    default:
	    	m, err := messageOf(f)
	    	if err != nil {
	    		// An invalid event payload ends the process, like a handler error.
	    		log.Printf("event on %s: %v", f.Topic, err)
	    		procs.CloseSession(f.Topic)
	    		if err := sock.WriteFrame(wire.Crashed(f.Topic, f.JoinRef)); err != nil {
	    			return
	    		}
	    		continue
	    	}
	    	procs.Deliver(m)
		}
	}
}

// wsWriter serializes frame writes onto one connection: gorilla allows
// a single concurrent writer, and the pump and the read loop share it.
type wsWriter struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

// WriteFrame encodes f and writes it as one text message.
func (w *wsWriter) WriteFrame(f wire.Frame) error {
	out, err := json.Marshal(f)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn.WriteMessage(websocket.TextMessage, out)
}

// writeReplies writes each reply's frames until the replies end or a
// write fails.
func writeReplies(sock *wsWriter, replies <-chan message.Reply) {
	for r := range replies {
		frames, err := framesOf(r)
		if err != nil {
			log.Printf("reply on %s: %v", r.Topic, err)
			return
		}
		for _, f := range frames {
			if err := sock.WriteFrame(f); err != nil {
				return
			}
		}
	}
}

// Mount calls the view's mount function with the connected context.
func (v *view) Mount(lv Ctx) (any, error) {
	state, err := v.mount(lv)
	if err != nil {
		return nil, fmt.Errorf("mount: %w", err)
	}
	return state, nil
}

// Render builds the state's tree with a newly initialized templ context.
func (v *view) Render(lv Ctx, state any) (*tree.Tree, error) {
	lv = lv.WithContext(templ.InitializeContext(lv))
	return v.render(lv, state).RenderTree(lv)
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

// spawnJoin checks that the topic matches the verified view name,
// then starts an interpreter and delivers the join.
func (app App) spawnJoin(procs *native.Conn, f wire.Frame, claims sessionToken, clientURL string) error {
	join := message.NewMessage(f.Topic, f.JoinRef, f.Ref, interpreter.Join{
		View: claims.View, URL: claims.URL, ClientURL: clientURL, Session: claims.Session,
	})
	// The topic must use the container ID from the signed view name,
	// with the client's "lv:" prefix.
	if f.Topic != "lv:"+viewID(claims.View) {
		return fmt.Errorf("topic %s is not the token's view", f.Topic)
	}
	v, err := app.engine.BootView(claims.View, app.viewOptions(claims.View)...)
	if err != nil {
		return err
	}
	procs.Spawn(v, join, app.viewMonitors(claims.View)...)
	return nil
}

// HandleClientEvent dispatches the event to a handler on state and
// returns that state for rendering.
func (v *view) HandleClientEvent(lv Ctx, state any, e Event) (any, error) {
	return state, dispatch(lv, state, e)
}

// ServerEvent is a message from another view process on this connection.
type ServerEvent = interpreter.ServerEvent

// ServerEventHandler lets a view's state receive messages from other
// processes through HandleServerEvent.
type ServerEventHandler interface {
	HandleServerEvent(lv Ctx, e ServerEvent)
}

// HandleServerEvent invokes the state's server event handler, if present,
// and returns the state for rendering.
func (v *view) HandleServerEvent(lv Ctx, state any, e ServerEvent) (any, error) {
	if h, ok := state.(ServerEventHandler); ok {
		h.HandleServerEvent(lv, e)
	}
	return state, nil
}
