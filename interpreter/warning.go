// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "sync"

// Warning is a message that page code or the library records through Warn.
type Warning struct {
	Message   string      `json:"message"`
	Attrs     [][2]string `json:"attrs"`     // key and value, as text
	Component string      `json:"component"` // the id of lv
	Source    string      `json:"source"`    // the caller's file and line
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

// Warn logs msg through slog and, in a page process, records it for the
// message's effects.
func (c Ctx) Warn(msg string, args ...any) {
	// HOLE(1): log through slog, and record the attributes, the component and the caller
	if c.warnings == nil {
		return
	}
	c.warnings.mu.Lock()
	defer c.warnings.mu.Unlock()
	c.warnings.list = append(c.warnings.list, Warning{Message: msg})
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
