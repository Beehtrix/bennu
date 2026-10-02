// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "github.com/bilus/live-templ/component"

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

// ClientEvent delivers a browser event to a view process.
type ClientEvent struct{ component.Event }

// NewClientEvent wraps a component's event.
func NewClientEvent(e component.Event) ClientEvent { return ClientEvent{Event: e} }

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
type Down struct{ Crash *CrashReport }

// NewDown creates a process termination notice with an optional crash report.
func NewDown(crash *CrashReport) Down { return Down{Crash: crash} }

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
func (ClientEvent) isMsg() {}
func (ServerEvent) isMsg() {}
func (Failure) isMsg()     {}
