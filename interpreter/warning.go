// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"
)

// Warning is a message that page code or the library records through Warn.
type Warning struct {
	Message   string
	Attrs     [][2]string // key and value, as text
	Component string      // the id of lv
	Source    string      // the caller's file and line
}

// newWarning returns a warning with its attributes, component and source.
func newWarning(message string, attrs [][2]string, component, source string) Warning {
	return Warning{Message: message, Attrs: attrs, Component: component, Source: source}
}

// Warnings is the payload of a Cast: a page process's warnings from one message.
type Warnings struct{ List []Warning }

// NewWarnings wraps the warnings of one message.
func NewWarnings(list []Warning) Warnings { return Warnings{List: list} }

// warnings holds a page process's warnings until the end of its message.
type warnings struct {
	mu   sync.Mutex
	list []Warning
}

// newWarnings returns a page process's holder, and nil for the dead render.
func newWarnings(connected bool) *warnings {
	if !connected {
		return nil
	}
	return &warnings{}
}

// Warn logs msg through slog with args as its attributes and, in a view's
// process, records it with the attributes as text, the component and the
// caller, for the message's effects.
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

// attrsOf reads slog's key and value arguments into pairs of text.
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

// Option configures an Interpreter.
type Option func(*Interpreter)

// WithWarningsTo sends the page's warnings to the process at the topic.
func WithWarningsTo(topic string) Option {
	return func(s *Interpreter) { s.warnTo = topic }
}

// resetWarnings returns the warnings recorded since the last reset and
// clears them, or none for the dead render.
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

// withWarnings sends the warnings recorded during the message to their
// destination, as one Cast after the message's own effects. Without a
// destination, it drops them, since Warn has logged them.
func (s *Interpreter) withWarnings(effects []Effect) []Effect {
	list := s.lv.resetWarnings()
	if len(list) == 0 || s.warnTo == "" {
		return effects
	}
	return append(effects, NewCast(s.warnTo, NewWarnings(list)))
}
