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

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/native"
	"github.com/bilus/live-templ/token"
	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// upgrader turns a request into a WebSocket connection.
var upgrader websocket.Upgrader

// Socket returns the WebSocket handler and the pattern to mount it under:
// mux.Handle(app.Socket()).
func (app App) Socket() (string, http.Handler) {
	return "GET /live/websocket", http.HandlerFunc(app.serveSocket)
}

// serveSocket upgrades the request to a WebSocket and routes each frame by
// its topic.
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
			// HOLE(1): reply "unmatched topic" to a join on live-templ:dev without development mode, and spawn nothing
			claims, clientURL, err := joinClaims(app.signer, f.Payload)
			if err == nil {
				err = app.spawnJoin(procs, f, claims, clientURL)
			}
			if err != nil {
				// an unanswerable join is the client's problem; the socket stays up
				// and the reply says nothing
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
	    		// a payload the process could not use crashes it, as a handler error would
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

// Mount builds the page state over the interpreter's connected Ctx.
func (p *livePage) Mount(lv Ctx) (any, error) {
	state, err := p.mount(lv)
	if err != nil {
		return nil, fmt.Errorf("mount: %w", err)
	}
	return state, nil
}

// View renders the state's tree through the page's markup, in a fresh templ context.
func (p *livePage) View(lv Ctx, state any) (*tree.Tree, error) {
	lv = lv.WithContext(templ.InitializeContext(lv))
	return p.view(lv, state).RenderTree(lv)
}

// joinClaims verifies a join payload's tokens and returns the session's
// claims beside the client's own URL, which nothing has verified.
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
		if static.Path != claims.Path {
			return sessionToken{}, "", errors.New("static token: another page's")
		}
	}
	return claims, body.URL, nil
}

// spawnJoin starts the process of a verified join by the join's topic: the
// development channel's on its topic, and otherwise the page's, whose topic
// must name the token's page.
func (app App) spawnJoin(procs *native.Conn, f wire.Frame, claims sessionToken, clientURL string) error {
	join := message.NewMessage(f.Topic, f.JoinRef, f.Ref, interpreter.Join{
		PageID: claims.Path, URL: claims.URL, ClientURL: clientURL, Session: claims.Session,
	})
	if f.Topic == devtool.Topic {
		procs.Spawn(app.engine.BootDevTools(), join)
		return nil
	}
	// The client takes the id from the container <div> and prefixes it with
	// "lv:".
	if f.Topic != "lv:"+pageID(claims.Path) {
		return fmt.Errorf("topic %s is not the token's page", f.Topic)
	}
	page, err := app.engine.BootPage(claims.Path, app.pageOptions()...)
	if err != nil {
		return err
	}
	procs.Spawn(page, join, app.pageMonitors()...)
	return nil
}

// HandleEvent runs the handler the event names over the state and
// returns the state for the next render.
func (p *livePage) HandleEvent(lv Ctx, state any, e Event) (any, error) {
	return state, dispatch(lv, state, e)
}
