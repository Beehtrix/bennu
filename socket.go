// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"errors"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// upgrader turns a request into a WebSocket connection.
var upgrader websocket.Upgrader

// Socket returns the live WebSocket route and its handler.
// Register both with mux.Handle(app.Socket()). The route stands under
// "/live", or under the path of WithSocketPath.
func (app App) Socket() (string, http.Handler) {
	// The client adds the transport's name to the socket's address.
	return "GET " + app.socketPath + "/websocket", http.HandlerFunc(app.serveSocket)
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
