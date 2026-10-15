// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx

import (
	"encoding/json"
	"fmt"

	"github.com/bilus/bennu/internal/effect"
)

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
