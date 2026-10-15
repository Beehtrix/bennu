// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx

// targets maps component ids to states from the last live render.
type targets struct{ byID map[string]any }

// newTargets creates a connected process's table or returns nil for a dead render.
func newTargets(connected bool) *targets {
	if !connected {
		return nil
	}
	return &targets{byID: map[string]any{}}
}

// Target records state under the Ctx's id and returns the Ctx.
// A dead render and the empty id record nothing.
func (c Ctx) Target(state any) Ctx {
	if c.targets == nil || c.id.IsEmpty() {
		return c
	}
	c.targets.byID[c.id.String()] = state
	return c
}

// targetOf returns the state recorded at id during the last render.
func (c Ctx) targetOf(id ID) (any, bool) {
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

// ResetTargets clears the components recorded by lv's last render.
func ResetTargets(lv Ctx) { lv.resetTargets() }

// TargetOf returns the state lv's last render recorded at id.
func TargetOf(lv Ctx, id ID) (any, bool) { return lv.targetOf(id) }
