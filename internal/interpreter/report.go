// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/message"
)

// stateLimit caps the formatted state in bytes.
const stateLimit = 8 << 10

// newCrashReport records the phase, error and state of a failure,
// including client event values and recovered panic frames when available.
func newCrashReport(phase string, m message.Msg, err error, state any) effect.CrashReport {
	var event string
	var values map[string]string
	if e, ok := m.(message.Event); ok {
		event, values = e.Method.String(), e.Values()
	}
	return effect.NewCrashReport(phase, event, values, err, stateText(state))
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

// crashKey names the session's crash report entry.
const crashKey = "_bennu_crash"

// CrashSession returns a session containing report as JSON for devtools' mount.
func CrashSession(report effect.CrashReport) map[string]string {
	// Marshalling cannot fail: effect.CrashReport contains only strings, ints,
	// bools and string maps.
	b, _ := json.Marshal(report)
	return map[string]string{crashKey: string(b)}
}

// LookupCrash reads the crash report from the session. It returns false
// for an absent entry, and an error if the entry is not a report.
func (c Ctx) LookupCrash() (effect.CrashReport, bool, error) {
	s := c.Session(crashKey)
	if s == "" {
		return effect.CrashReport{}, false, nil
	}
	var r effect.CrashReport
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return effect.CrashReport{}, false, fmt.Errorf("crash in session: %w", err)
	}
	return r, true, nil
}
