// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package message

import (
	"maps"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/target"
)

// Msg is an interpreter input. Its implementations define the process
// message protocol.
type Msg interface{ isMsg() }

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

// Event delivers a client's event, with the method it named and its values.
type Event struct {
	Method target.Method
	values map[string]string
}

// NewEvent returns a method's event with a copy of the values.
func NewEvent(m target.Method, values map[string]string) Event {
	return Event{Method: m, values: maps.Clone(values)}
}

// Value returns the named value and whether the client sent it.
func (e Event) Value(key string) (string, bool) {
	v, ok := e.values[key]
	return v, ok
}

// Values returns a copy of the event's values.
func (e Event) Values() map[string]string { return maps.Clone(e.values) }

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

func (Join) isMsg()        {}
func (Event) isMsg()       {}
func (ServerEvent) isMsg() {}
func (Failure) isMsg()     {}
