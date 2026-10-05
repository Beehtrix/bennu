// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/a-h/templ"
	"github.com/gorilla/websocket"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/tree"
)

// upgrader turns a request into a WebSocket connection.
var upgrader websocket.Upgrader

// Socket returns the live WebSocket route and its handler.
// Register both with mux.Handle(app.Socket()).
func (app App) Socket() (string, http.Handler) {
	return "GET /live/websocket", http.HandlerFunc(app.serveSocket)
}

// serveSocket upgrades a request with the supported serializer version
// and delegates the connection to the engine. It closes the connection
// on return and logs errors other than WebSocket closure.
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
	if err := app.engine.Serve(r.Context(), conn, newWSWriter(conn)); err != nil && !closed(err) {
		log.Println("socket:", err)
	}
}

// wsWriter holds a gorilla connection and a mutex for concurrent writes.
// Its Write method locks around each text message to satisfy gorilla's
// limit of one concurrent writer per connection.
type wsWriter struct {
	mu   sync.Mutex
	conn *websocket.Conn
}

func newWSWriter(conn *websocket.Conn) *wsWriter { return &wsWriter{conn: conn} }

// Write holds the mutex while sending p as one WebSocket text message.
func (w *wsWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.conn.WriteMessage(websocket.TextMessage, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

// closed recognizes gorilla close errors and ErrCloseSent.
func closed(err error) bool {
	var ce *websocket.CloseError
	return errors.As(err, &ce) || errors.Is(err, websocket.ErrCloseSent)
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
	return v.render(lv, state)
}

// HandleClientEvent dispatches the event to a handler on state and
// returns that state for rendering.
func (v *view) HandleClientEvent(lv Ctx, state any, e message.Event) (any, error) {
	return state, interpreter.Dispatch(lv, state, e)
}

// ServerEvent is a message from another view process on this connection.
type ServerEvent = message.ServerEvent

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
