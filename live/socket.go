// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/channel"
)

// join answers a phx_join: verify the token, find the page by its path,
// render it again, and encode the tree the client boots from.
func (app App) join(ctx context.Context, f channel.Frame) (json.RawMessage, error) {
	var payload struct {
		Session string `json:"session"`
	}
	if err := json.Unmarshal(f.Payload, &payload); err != nil {
		return nil, fmt.Errorf("join payload: %w", err)
	}
	claims, err := verifySession(app.secret, payload.Session)
	if err != nil {
		return nil, err
	}
	page, ok := app.routes.get(claims.Path)
	if !ok {
		return nil, fmt.Errorf("unknown page %q", claims.Path)
	}
	// Mount sees the URL from the token. The payload has a url of its own,
	// but the client controls that one, so it is ignored.
	req, err := http.NewRequest(http.MethodGet, claims.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("token url %q: %w", claims.URL, err)
	}
	c, err := mountPage(page, newCtx(ctx, req, true))
	if err != nil {
		return nil, err
	}
	rendered, err := c.Tree(ctx)
	if err != nil {
		return nil, fmt.Errorf("build tree: %w", err)
	}
	wire, err := rendered.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("encode tree: %w", err)
	}
	return fmt.Appendf(nil, `{"rendered":%s,"liveview_version":"1.2.8"}`, wire), nil
}

// The handler with the above logic is provided by the =Socket= method of an =App=.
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
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var f channel.Frame
			if err := json.Unmarshal(data, &f); err != nil {
				log.Println("bad frame:", err)
				return
			}
			response := json.RawMessage(`{}`)
			if f.Event == "phx_join" {
				rendered, err := app.join(r.Context(), f)
				if err != nil {
					// an unanswerable join is the client's problem; the socket
					// stays up and the reply says nothing
					log.Println("join:", err)
				} else {
					response = rendered
				}
			}
			out, err := json.Marshal(channel.Reply(f, response))
			if err != nil {
				log.Println("encode reply:", err)
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, out); err != nil {
				return
			}
		}
	})
}
