// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/message"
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
				claims, err :=  joinClaims(app.secret, f.Payload)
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
					PageID: claims.Path, URL: claims.URL,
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

// joinClaims decodes a join payload and verifies the token inside it.
func joinClaims(secret []byte, payload []byte) (sessionClaims, error) {
	var body struct {
		Session string `json:"session"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return sessionClaims{}, fmt.Errorf("join payload: %w", err)
	}
	return verifySession(secret, body.Session)
}

// Mount rebuilds the dead render's request from url and builds the page
// state over a connected Ctx.
func (p *livePage) Mount(ctx context.Context, url string) (any, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("token url %q: %w", url, err)
	}
	setPathValues(req, p.path)
	state, err := p.mount(newCtx(ctx, req, true))
	if err != nil {
		return nil, fmt.Errorf("mount: %w", err)
	}
	return state, nil
}

// setPathValues matches req's path against the route pattern and fills
// the request's path values: names from the pattern, values from the URL.
func setPathValues(req *http.Request, pattern string) {
	segs := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	for i, part := range strings.Split(strings.Trim(pattern, "/"), "/") {
		if len(part) < 2 || part[0] != '{' || part[len(part)-1] != '}' {
			continue
		}
		name := part[1 : len(part)-1]
		if wild, ok := strings.CutSuffix(name, "..."); ok {
			if i < len(segs) {
				req.SetPathValue(wild, strings.Join(segs[i:], "/"))
			}
			return
		}
		if name != "$" && i < len(segs) {
			req.SetPathValue(name, segs[i])
		}
	}
}

// Render pairs the state with the page's markup.
func (p *livePage) Render(state any) component.Component {
	return p.pageFn(state)
}

// HandleEvent runs the named handler over the state and returns the
// state for the next render.
func (p *livePage) HandleEvent(state any, name string) (any, error) {
	return state, dispatch(state, name)
}
