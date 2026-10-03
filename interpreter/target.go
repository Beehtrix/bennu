// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import "github.com/bilus/live-templ/component"

// targets maps component ids to states from the last live render.
type targets struct{ byID map[string]any }

// newTargets creates a connected process's table or returns nil for a dead render.
func newTargets(connected bool) *targets {
	if !connected {
		return nil
	}
	return &targets{byID: map[string]any{}}
}

// Target records state under the context's component id.
// An empty id or a dead render records nothing.
func (c Ctx) Target(state any) {
	if c.targets == nil || c.id.IsEmpty() {
		return
	}
	c.targets.byID[c.id.String()] = state
}

// TargetOf returns the state recorded at id during the last render.
func (c Ctx) TargetOf(id component.ID) (any, bool) {
	if c.targets == nil {
		return nil, false
	}
	state, ok := c.targets.byID[id.String()]
	return state, ok
}

// resetTargets clears the table before each render.
func (c Ctx) resetTargets() {
	if c.targets != nil {
		clear(c.targets.byID)
	}
}
