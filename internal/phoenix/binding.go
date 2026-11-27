// Package phoenix describes the phx- attributes that the Phoenix LiveView
// client reads from the page. The names are those of the client 1.2.8,
// which bennu ships: it reads each by its exact name, on any element.
package phoenix

import "strings"

// TODO(bilus): Investigate how test/steps.go and internal/transform can read
// the names from this package; each reads them by a rule of its own.

// BindingKind is what the client reads from a phx- attribute's value.
type BindingKind int

const (
	// NoBinding is a name without the prefix phx-.
	NoBinding BindingKind = iota
	// UnknownBinding has the prefix phx- and no name that the client reads.
	UnknownBinding
	// EventBinding holds the name of an event for the server, or JS commands.
	EventBinding
	// CommandBinding holds JS commands alone; the client fails on an event name.
	CommandBinding
	// ParamBinding holds one value of the event's payload.
	ParamBinding
	// OptionBinding holds text that the client reads itself: a target, a
	// hook's name, a setting, or nothing beyond its presence.
	OptionBinding
)

// KindOfBinding returns the kind of the attribute with the given name.
//
//	phx-click       EventBinding
//	phx-value-id    ParamBinding
//	phx-mounted     CommandBinding
//	phx-debounce    OptionBinding
//	phx-clck        UnknownBinding
//	title           NoBinding
func KindOfBinding(name string) BindingKind {
	if !strings.HasPrefix(name, prefix) {
		return NoBinding
	}
	if key, ok := strings.CutPrefix(name, paramPrefix); ok && key != "" {
		return ParamBinding
	}
	if kind, ok := bindings[name]; ok {
		return kind
	}
	return UnknownBinding
}

// prefix starts the name of every binding.
const prefix = "phx-"

// paramPrefix starts the name of a binding that holds a value of the payload.
const paramPrefix = "phx-value-"

// bindings holds the kind of each binding with a fixed name. The window
// has four events alone, so its names stand here in full.
var bindings = map[string]BindingKind{
	"phx-click":           EventBinding,
	"phx-click-away":      EventBinding,
	"phx-change":          EventBinding,
	"phx-submit":          EventBinding,
	"phx-blur":            EventBinding,
	"phx-focus":           EventBinding,
	"phx-keydown":         EventBinding,
	"phx-keyup":           EventBinding,
	"phx-window-blur":     EventBinding,
	"phx-window-focus":    EventBinding,
	"phx-window-keydown":  EventBinding,
	"phx-window-keyup":    EventBinding,
	"phx-viewport-top":    EventBinding,
	"phx-viewport-bottom": EventBinding,
	"phx-auto-recover":    EventBinding,
	"phx-progress":        EventBinding,

	"phx-mounted":      CommandBinding,
	"phx-remove":       CommandBinding,
	"phx-connected":    CommandBinding,
	"phx-disconnected": CommandBinding,

	"phx-target":                  OptionBinding,
	"phx-hook":                    OptionBinding,
	"phx-key":                     OptionBinding,
	"phx-debounce":                OptionBinding,
	"phx-throttle":                OptionBinding,
	"phx-update":                  OptionBinding,
	"phx-disable-with":            OptionBinding,
	"phx-drop-target":             OptionBinding,
	"phx-viewport-overrun-target": OptionBinding,
	"phx-trigger-action":          OptionBinding,
	"phx-track-static":            OptionBinding,
	"phx-no-unused-field":         OptionBinding,
	"phx-patch-focused":           OptionBinding,
}
