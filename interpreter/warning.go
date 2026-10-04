// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"
)

// Warning records a Warn message with its attributes and call site.
type Warning struct {
	Message   string
	Attrs     [][2]string // attribute keys and values formatted as text
	Component string      // component ID from the calling Ctx
	Source    string      // Warn caller's file and line
}

// newWarning assembles a warning from its message and source details.
func newWarning(message string, attrs [][2]string, component, source string) Warning {
	return Warning{Message: message, Attrs: attrs, Component: component, Source: source}
}

// Warn is the effect holding the warnings one message's handling recorded.
type Warn struct{ List []Warning }

// NewWarn creates the effect from list.
func NewWarn(list []Warning) Warn { return Warn{List: list} }

// Warnings is the payload a monitor receives with a process's warnings.
type Warnings struct{ List []Warning }

// NewWarnings creates the payload from list.
func NewWarnings(list []Warning) Warnings { return Warnings{List: list} }

// warnings collects a process's warnings between resets.
type warnings struct {
	mu   sync.Mutex
	list []Warning
}

// newWarnings allocates a collection for a connected process, or returns nil.
func newWarnings(connected bool) *warnings {
	if !connected {
		return nil
	}
	return &warnings{}
}

// Warn logs msg and args through slog. In a connected process, it also
// records the attributes as text, the component ID and the call site
// for delivery with the current message's effects.
func (c Ctx) Warn(msg string, args ...any) {
	slog.Warn(msg, args...)
	if c.warnings == nil {
		return
	}
	source := ""
	if _, file, line, ok := runtime.Caller(1); ok {
		source = fmt.Sprintf("%s:%d", file, line)
	}
	c.warnings.mu.Lock()
	defer c.warnings.mu.Unlock()
	c.warnings.list = append(c.warnings.list, newWarning(msg, attrsOf(args), c.id.String(), source))
}

// attrsOf converts slog arguments to textual key-value pairs.
func attrsOf(args []any) [][2]string {
	r := slog.NewRecord(time.Time{}, slog.LevelWarn, "", 0)
	r.Add(args...)
	var attrs [][2]string
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, [2]string{a.Key, a.Value.String()})
		return true
	})
	return attrs
}

// resetWarnings takes the accumulated warnings and empties the collection.
// It returns nil for a dead render.
func (c Ctx) resetWarnings() []Warning {
	if c.warnings == nil {
		return nil
	}
	c.warnings.mu.Lock()
	defer c.warnings.mu.Unlock()
	list := c.warnings.list
	c.warnings.list = nil
	return list
}

// withWarnings appends the message's warnings as one Warn effect after its others.
func (s *Interpreter) withWarnings(effects []Effect) []Effect {
	list := s.lv.resetWarnings()
	if len(list) == 0 {
		return effects
	}
	return append(effects, NewWarn(list))
}
