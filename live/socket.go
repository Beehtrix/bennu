// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/message"
	"github.com/bilus/live-templ/token"
	"github.com/bilus/live-templ/tree"
)

// The handler for the path is provided by the =Socket= method of an =App=.
var upgrader websocket.Upgrader

// Socket returns the WebSocket handler and the pattern to mount it under:
// mux.Handle(app.Socket()).
func (app App) Socket() (string, http.Handler) {
	return "GET /live/websocket", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		procs, err := app.engine.NewConn(sock)
		if err != nil {
			log.Fatalf("internal error: cannot create conn: %v", err)
		}
		defer procs.Close()
		empty := json.RawMessage(`{}`)
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var f channel.Frame
			if err := json.Unmarshal(data, &f); err != nil {
				log.Printf("bad frame: %v", err)
				return
			}
			switch {
			case f.Event == "phx_join":
				claims, clientURL, err := joinClaims(app.signer, f.Topic, f.Payload)
				if err != nil {
					// an unanswerable join is the client's problem; the socket
					// stays up and the reply says nothing
					log.Println("join:", err)
					if err := sock.WriteFrame(channel.Reply(f, empty)); err != nil {
						return
					}
					continue
				}
				procs.Spawn(message.Join{
					Topic: f.Topic, JoinRef: f.JoinRef, Ref: f.Ref,
					PageID: claims.Path, URL: claims.URL, ClientURL: clientURL, Session: claims.Session,
				})
			case f.Topic == "phoenix":
			if err := sock.WriteFrame(channel.Reply(f, empty)); err != nil {
			        return
			}
		
			case f.Event == "phx_leave":
				procs.CloseSession(f.Topic)
				if err := sock.WriteFrame(channel.Reply(f, empty)); err != nil {
					return
				}
		    default:
		        procs.Deliver(f.Topic, message.ClientEvent{
		            Topic: f.Topic, JoinRef: f.JoinRef, Ref: f.Ref, Payload: f.Payload,
		        })
			}
		}
	})
}

// wsWriter serializes frame writes onto one connection: gorilla allows a
// single concurrent writer, and every page process writes through it.
type wsWriter struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

// WriteFrame encodes f and writes it as one text message.
func (w *wsWriter) WriteFrame(f channel.Frame) error {
	out, err := json.Marshal(f)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn.WriteMessage(websocket.TextMessage, out)
}

// Mount builds the page state over the interpreter's connected Ctx.
func (p *livePage) Mount(lv Ctx) (any, error) {
	state, err := p.mount(lv)
	if err != nil {
		return nil, fmt.Errorf("mount: %w", err)
	}
	return state, nil
}

// View renders the state's tree through the page's markup, with the Ctx
// as the render's context.
func (p *livePage) View(lv Ctx, state any) (*tree.Tree, error) {
	return p.view(lv, state).RenderTree(lv)
}

// joinClaims decodes a join payload: it verifies the tokens inside it,
// checks that the topic and the static token belong to the session
// token's page, and returns that token's payload beside the client's own
// URL, which nothing has verified.
func joinClaims(
	signer token.Signer,
	topic string,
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
	// The client takes the id from the container <div> and prefixes it with
	// "lv:".
	if topic != "lv:"+pageID(claims.Path) {
		return sessionToken{}, "", fmt.Errorf("topic %s is not the token's page", topic)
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

// HandleEvent runs the handler the event names over the state and
// returns the state for the next render.
func (p *livePage) HandleEvent(lv Ctx, state any, e Event) (any, error) {
	return state, dispatch(lv, state, e)
}
