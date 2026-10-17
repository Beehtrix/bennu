// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx

import (
	"fmt"
	"reflect"
)

// targets maps component ids to states from the last render, with its first error.
type targets struct {
	byID      map[string]any
	connected bool  // false for a dead render, whose table serves the check alone
	err       error // the render's first state that no id can name
}

// newTargets creates a render's table: a dead render's serves the check alone.
func newTargets(connected bool) *targets {
	return &targets{byID: map[string]any{}, connected: connected}
}

// Target records state under the Ctx's id and returns the Ctx.
// The empty id records nothing. A state that is no pointer, or a
// second state under one id, fails the render: see RenderError.
func (c Ctx) Target(state any) Ctx {
	if c.targets == nil || c.id.IsEmpty() {
		return c
	}
	c.targets.record(c.id.String(), state)
	return c
}

// record keeps state under id, or the render's first error.
func (t *targets) record(id string, state any) {
	if t.err != nil {
		return
	}
	if reflect.ValueOf(state).Kind() != reflect.Pointer {
		t.err = fmt.Errorf("the state under the id %s is a %T, not a pointer, so no id can tell it from another", id, state)
		return
	}
	if prev, ok := t.byID[id]; ok && prev != state {
		t.err = fmt.Errorf("two states under the id %s, a %T and a %T, but one id must lead to one state", id, prev, state)
		return
	}
	t.byID[id] = state
}

// targetOf returns the state recorded at id during the last connected render.
func (c Ctx) targetOf(id ID) (any, bool) {
	if c.targets == nil || !c.targets.connected {
		return nil, false
	}
	state, ok := c.targets.byID[id.String()]
	return state, ok
}

// resetTargets clears the table and its error before each render.
func (c Ctx) resetTargets() {
	if c.targets != nil {
		clear(c.targets.byID)
		c.targets.err = nil
	}
}

// RenderError returns the error of lv's last render's states, or nil.
func RenderError(lv Ctx) error {
	if lv.targets == nil {
		return nil
	}
	return lv.targets.err
}

// ResetRender clears the components and the id texts of lv's last render.
func ResetRender(lv Ctx) { lv.resetTargets(); lv.resetPaths() }

// TargetOf returns the state lv's last render recorded at id.
func TargetOf(lv Ctx, id ID) (any, bool) { return lv.targetOf(id) }
