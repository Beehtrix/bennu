// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package event defines what a process receives, and routes a client event to its handler.
package event

import (
	"slices"

	"github.com/bilus/bennu/internal/effect"
)

// Event is an interpreter input. Its implementations define the process
// message protocol.
type Event interface{ isEvent() }

// Join requests a connected mount and the resulting tree.
// View names a registered view. View, URL and Session come from the
// verified session token: URL is the dead render's URL, and Session
// is its session map. ClientURL comes from the unsigned join payload.
// The interpreter checks ClientURL against URL before mounting the
// view, so callers must supply the verified token fields separately.
type Join struct {
	View      string
	URL       string
	ClientURL string
	Session   map[string]string
}

// ClientEvent delivers a client's event, with the method it named and its values.
type ClientEvent struct {
	Method Method
	values map[string][]string
}

// NewClientEvent creates a client event for m, copying each list of values.
// Keys with empty lists are omitted.
func NewClientEvent(m Method, values map[string][]string) ClientEvent {
	copied := make(map[string][]string, len(values))
	for key, list := range values {
		if len(list) > 0 {
			copied[key] = slices.Clone(list)
		}
	}
	return ClientEvent{Method: m, values: copied}
}

// Value returns the last value for key and reports whether the client sent it.
func (e ClientEvent) Value(key string) (string, bool) {
	list := e.values[key]
	if len(list) == 0 {
		return "", false
	}
	return list[len(list)-1], true
}

// List returns a copy of all values for key in the order the client sent them.
// The boolean reports whether the client sent the key.
func (e ClientEvent) List(key string) ([]string, bool) {
	list := e.values[key]
	return slices.Clone(list), len(list) > 0
}

// Values returns a map from each sent key to its last value.
func (e ClientEvent) Values() map[string]string {
	last := make(map[string]string, len(e.values))
	for key := range e.values {
		last[key], _ = e.Value(key)
	}
	return last
}

// ServerEvent delivers a payload from another process on the same
// connection and identifies the sender by topic.
type ServerEvent struct {
	From    string
	Payload any
}

// NewServerEvent pairs a payload with its sender's topic.
func NewServerEvent(from string, payload any) ServerEvent {
	return ServerEvent{From: from, Payload: payload}
}

// Down notifies a monitor that a process has ended. Crash contains the
// report if the process crashed; otherwise it is nil.
type Down struct{ Crash *effect.CrashReport }

// NewDown creates a process termination notice with an optional crash report.
func NewDown(crash *effect.CrashReport) Down { return Down{Crash: crash} }

// Warnings is the payload a monitor receives with a process's warnings.
type Warnings struct{ List []effect.Warning }

// NewWarnings creates the payload from list.
func NewWarnings(list []effect.Warning) Warnings { return Warnings{List: list} }

// Failure asks a process to crash for an engine failure outside the view:
// an undecodable event payload or a panic during frame handling.
// Phase identifies the failed operation.
type Failure struct {
	Phase string
	Err   error
}

// NewFailure creates a failure message with the operation's phase and error.
func NewFailure(phase string, err error) Failure { return Failure{Phase: phase, Err: err} }

func (Join) isEvent()        {}
func (ClientEvent) isEvent() {}
func (ServerEvent) isEvent() {}
func (Failure) isEvent()     {}
