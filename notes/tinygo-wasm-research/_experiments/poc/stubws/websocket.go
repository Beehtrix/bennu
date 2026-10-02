// Package websocket stubs the gorilla/websocket API of the live package.
package websocket

import (
	"errors"
	"net/http"
)

// TextMessage is the message type of a text frame.
const TextMessage = 1

// errStub is the error of every stubbed call.
var errStub = errors.New("websocket: a stub, since TinyGo cannot compile gorilla/websocket")

// Conn is a connection that fails every read and write.
type Conn struct{}

// Close returns nil.
func (c *Conn) Close() error { return nil }

// ReadMessage returns errStub.
func (c *Conn) ReadMessage() (int, []byte, error) { return 0, nil, errStub }

// WriteMessage returns errStub.
func (c *Conn) WriteMessage(int, []byte) error { return errStub }

// Upgrader is an upgrader that fails every upgrade.
type Upgrader struct{}

// Upgrade returns errStub.
func (u *Upgrader) Upgrade(http.ResponseWriter, *http.Request, http.Header) (*Conn, error) {
	return nil, errStub
}
