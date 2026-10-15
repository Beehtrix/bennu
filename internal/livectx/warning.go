// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/bilus/bennu/internal/effect"
)

// warnings collects a process's warnings between resets.
type warnings struct {
	mu   sync.Mutex
	list []effect.Warning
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
	c.warnings.list = append(c.warnings.list, effect.NewWarning(msg, attrsOf(args), c.id.String(), source))
}

// attrsOf converts slog arguments to textual key-value pairs.
func attrsOf(args []any) []effect.Attr {
	r := slog.NewRecord(time.Time{}, slog.LevelWarn, "", 0)
	r.Add(args...)
	var attrs []effect.Attr
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, effect.NewAttr(a.Key, a.Value.String()))
		return true
	})
	return attrs
}

// resetWarnings takes the accumulated warnings and empties the collection.
// It returns nil for a dead render.
func (c Ctx) resetWarnings() []effect.Warning {
	if c.warnings == nil {
		return nil
	}
	c.warnings.mu.Lock()
	defer c.warnings.mu.Unlock()
	list := c.warnings.list
	c.warnings.list = nil
	return list
}

// ResetWarnings takes lv's collected warnings and empties the collection.
func ResetWarnings(lv Ctx) []effect.Warning { return lv.resetWarnings() }
