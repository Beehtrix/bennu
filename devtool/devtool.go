// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package devtool runs the development channel, which pushes a
// connection's warnings and crash reports to the overlay.
package devtool

import (
	"sync/atomic"

	"github.com/bilus/live-templ/interpreter"
)

// Topic is the development channel's topic.
const Topic = "live-templ:dev"

// Interpreter is the development channel's behaviour: it answers the overlay
// and turns the page processes' server events into pushes.
type Interpreter struct{ closed atomic.Bool }

// New returns the development channel's interpreter.
func New() *Interpreter { return &Interpreter{} }

// Handle answers the overlay's join and client events, and pushes the
// warnings and crash reports that server events carry.
func (d *Interpreter) Handle(m interpreter.Msg) ([]interpreter.Effect, bool) {
	if d.closed.Load() {
		return nil, true
	}
	switch m := m.(type) {
	case interpreter.Join:
		return []interpreter.Effect{interpreter.NewAck()}, false
	case interpreter.ClientEvent:
		// HOLE(1): answer with an ok reply
		return nil, false
	case interpreter.ServerEvent:
		switch p := m.Payload.(type) {
		case interpreter.Warnings:
			return []interpreter.Effect{interpreter.NewPush("warnings", newWarningsPayload(m.From, p.List))}, false
		case interpreter.Down:
			// HOLE(2): push the crash report of a crashed page process
			return nil, false
		}
	}
	return nil, false
}

// Close ends the interpreter from any goroutine: Handle ignores every later
// message.
func (d *Interpreter) Close() { d.closed.Store(true) }

// warningsPayload is the payload of a warnings push.
type warningsPayload struct {
	Topic    string                `json:"topic"`
	Warnings []interpreter.Warning `json:"warnings"`
}

func newWarningsPayload(topic string, list []interpreter.Warning) warningsPayload {
	return warningsPayload{Topic: topic, Warnings: list}
}

// crashPayload is the payload of a crash push.
type crashPayload struct {
	Topic  string             `json:"topic"`
	Report interpreter.CrashReport `json:"report"`
}

func newCrashPayload(topic string, r interpreter.CrashReport) crashPayload {
	return crashPayload{Topic: topic, Report: r}
}
