// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/event"
)

// stateLimit caps the formatted state in bytes.
const stateLimit = 8 << 10

// newCrashReport records the phase, error and state of a failure,
// including client event values and recovered panic frames when available.
func newCrashReport(phase string, m event.Event, err error, state any) effect.CrashReport {
	var name string
	var values map[string]string
	if e, ok := m.(event.ClientEvent); ok {
		name, values = e.Method.String(), e.Values()
	}
	return effect.NewCrashReport(phase, name, values, err, stateText(state))
}

// stateText formats state with %+v and truncates it to stateLimit bytes.
func stateText(state any) string {
	text := fmt.Sprintf("%+v", state)
	if len(text) > stateLimit {
		text = strings.ToValidUTF8(text[:stateLimit], "")
	}
	return text
}

// NewInternalCrash calls effect.NewCrashOf with PhaseInternal, preserving panic frames.
// This phase identifies a library panic outside the view's code.
func NewInternalCrash(err error) effect.Crash { return effect.NewCrashOf(PhaseInternal, err) }
