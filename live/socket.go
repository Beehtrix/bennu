// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/bilus/live-templ/channel"
	"github.com/bilus/live-templ/tree"
)

// registry holds one tree per live page.
type registry struct {
	mu    sync.Mutex
	trees map[string]*tree.Tree
}

func newRegistry() *registry {
	return &registry{trees: map[string]*tree.Tree{}}
}

func (r *registry) put(id string, t *tree.Tree) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.trees[id] = t
}

func (r *registry) get(id string) (*tree.Tree, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.trees[id]
	return t, ok
}

// The handler with the above logic is provided by the =Socket= method of an =App=.
var upgrader websocket.Upgrader

// Socket returns the handler for the client's WebSocket connection.
func (app App) Socket() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				if t, ok := app.trees.get(strings.TrimPrefix(f.Topic, "lv:")); ok {
					wire, err := t.MarshalJSON()
					if err != nil {
						log.Println("encode tree:", err)
						return
					}
					response = fmt.Appendf(nil, `{"rendered":%s,"liveview_version":"1.2.8"}`, wire)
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
