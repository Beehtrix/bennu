// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/bilus/live-templ/internal/safe"
)

// CrashReport records a process failure for display in devtools.
type CrashReport struct {
	Phase   string // operation during which the failure occurred
	Event   string
	Values  map[string]string
	Message string
	Frames  []StackFrame
	State   string // state formatted with %+v, limited to 8 KiB
}

// StackFrame identifies a function call in a crash report's stack.
type StackFrame struct {
	Function string
	File     string
	Line     int
	Library  bool // function outside the main module
}

// stateLimit caps the formatted state in bytes.
const stateLimit = 8 << 10

// newCrashReport records the phase, error and state of a failure,
// including client event values and recovered panic frames when available.
func newCrashReport(phase string, m Msg, err error, state any) CrashReport {
	var event string
	var values map[string]string
	if e, ok := m.(ClientEvent); ok {
		event, values = e.Event.Method.String(), e.Event.Values()
	}
	message, frames := describe(err)
	return CrashReport{Phase: phase, Event: event, Values: values, Message: message, Frames: frames, State: stateText(state)}
}

// describe returns err's report message and recovered panic frames.
// Interpreter panics supply their own frames. For safe.Run panics, it uses
// the program counters and an internal error message without the log stack.
// Other errors supply their text and no frames.
func describe(err error) (string, []StackFrame) {
	var p panicked
	if errors.As(err, &p) {
		return err.Error(), framesOf(p.pcs)
	}
	var library *safe.PanicError
	if errors.As(err, &library) {
		return fmt.Sprintf("internal error: %v", library.Value), framesOf(library.PCs)
	}
	return err.Error(), nil
}

// stateText formats state with %+v and truncates it to stateLimit bytes.
func stateText(state any) string {
	text := fmt.Sprintf("%+v", state)
	if len(text) > stateLimit {
		text = strings.ToValidUTF8(text[:stateLimit], "")
	}
	return text
}

// panicked stores a recovered panic value, its printable stack and the
// program counters used to build report frames.
type panicked struct {
	value any
	stack []byte
	pcs   []uintptr
}

// newPanicked captures a recovered value and the current stack,
// starting the report's program counters at its caller.
func newPanicked(value any) panicked {
	pcs := make([]uintptr, 64)
	return panicked{value: value, stack: debug.Stack(), pcs: pcs[:runtime.Callers(2, pcs)]}
}

// Error formats the recovered value with a panic prefix.
func (p panicked) Error() string { return fmt.Sprintf("panic: %v", p.value) }

// stackText returns a recovered panic's stack with a leading newline.
// For other errors, it returns an empty string.
func stackText(err error) string {
	var p panicked
	if errors.As(err, &p) {
		return "\n" + string(p.stack)
	}
	return ""
}

// framesOf resolves program counters into report frames.
func framesOf(pcs []uintptr) []StackFrame {
	var frames []StackFrame
	it := runtime.CallersFrames(pcs)
	for {
		f, more := it.Next()
		frames = append(frames, newStackFrame(f.Function, f.File, f.Line))
		if !more {
			return frames
		}
	}
}

// newStackFrame records a function's source location and classifies it
// as application or library code.
func newStackFrame(function, file string, line int) StackFrame {
	return StackFrame{Function: function, File: file, Line: line, Library: isLibrary(function)}
}

// mainModule holds the module path used to identify application functions.
var mainModule = mainModulePath()

// mainModulePath returns the main module path from build information.
func mainModulePath() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		return bi.Main.Path
	}
	return ""
}

// isLibrary classifies functions outside the main module as library code.
// Functions in package main always count as application code.
func isLibrary(function string) bool {
	if strings.HasPrefix(function, "main.") {
		return false
	}
	inside := mainModule != "" && (strings.HasPrefix(function, mainModule+"/") || strings.HasPrefix(function, mainModule+"."))
	return !inside
}

// crashKey names the session's crash report entry.
const crashKey = "crash"

// CrashSession returns a session containing report as JSON for devtools' mount.
func CrashSession(report CrashReport) map[string]string {
	// Marshalling cannot fail: CrashReport contains only strings, ints,
	// bools and string maps.
	b, _ := json.Marshal(report)
	return map[string]string{crashKey: string(b)}
}

// SessionCrash reads the crash report from lv's session. It returns false
// for an absent entry, and an error if the entry is not a report.
func SessionCrash(lv Ctx) (CrashReport, bool, error) {
	s := lv.Session(crashKey)
	if s == "" {
		return CrashReport{}, false, nil
	}
	var r CrashReport
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return CrashReport{}, false, fmt.Errorf("crash in session: %w", err)
	}
	return r, true, nil
}
