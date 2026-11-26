// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package effect

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/a-h/templ"

	"github.com/bilus/bennu/internal/safe"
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
	// Line is 1-based.
	Line int
	// Column is 0-based because that's how templ reports it.
	Column  int
	Library bool // function outside the main module
}

// NewCrashReport records a failure in phase, with Describe's reading of err.
func NewCrashReport(phase, event string, values map[string]string, err error, state string) CrashReport {
	message, frames := Describe(err)
	return CrashReport{Phase: phase, Event: event, Values: values, Message: message, Frames: frames, State: state}
}

// Describe returns err's report message and recovered panic frames.
// A Panicked error supplies its own frames. For safe.Run panics, it uses
// the program counters and an internal error message without the log stack.
// A templ.Error supplies one frame, the place of the template's expression.
// Other errors supply their text and no frames.
func Describe(err error) (string, []StackFrame) {
	var p Panicked
	if errors.As(err, &p) {
		return err.Error(), framesOf(p.pcs)
	}
	var library *safe.PanicError
	if errors.As(err, &library) {
		return fmt.Sprintf("internal error: %v", library.Value), framesOf(library.PCs)
	}
	var value templ.Error
	if errors.As(err, &value) {
		// templ counts a line from 1 and a column from 0, and both name
		// the end of the expression. Its generator writes them so:
		//
		//	line := int(expression.Range.To.Line + 1)
		//	col := int(expression.Range.To.Col)
		//
		// The frame keeps both numbers as the error holds them, so it agrees
		// with the error's own text.
		return err.Error(), []StackFrame{{File: value.FileName, Line: value.Line, Column: value.Col}}
	}
	return err.Error(), nil
}

// Panicked wraps a recovered panic value with its stack and program counters.
type Panicked struct {
	value any
	stack []byte
	pcs   []uintptr
}

// NewPanicked captures a recovered value and the current stack,
// starting the report's program counters at its caller.
func NewPanicked(value any) Panicked {
	pcs := make([]uintptr, 64)
	return Panicked{value: value, stack: debug.Stack(), pcs: pcs[:runtime.Callers(2, pcs)]}
}

// Error formats the recovered value with a panic prefix.
func (p Panicked) Error() string { return fmt.Sprintf("panic: %v", p.value) }

// StackText returns a recovered panic's stack with a leading newline.
// For other errors, it returns an empty string.
func StackText(err error) string {
	var p Panicked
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
