// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bilus/live-templ/gosrc"
)

// loopSlot renders a for loop: a row per element, from the body's own statics, slots and code blocks.
type loopSlot struct {
	excerpt          // the header, as written
	vars    []string // the loop's variables
	rangeOf string   // the ranged expression, or nothing for a three-clause loop
	key     string   // the variable holding the row's key
	statics []string
	slots   []slot
	codes   []codeBlock
}

func newLoopSlot(header excerpt, f gosrc.For, key string, statics []string, slots []slot, codes []codeBlock) loopSlot {
	return loopSlot{excerpt: header, vars: f.Vars, rangeOf: f.Range, key: key, statics: statics, slots: slots, codes: codes}
}

// checkLoops rejects a loop over a map field, whose order changes on every render.
func checkLoops(t liveTempl, pkg gosrc.Package) error {
	state, err := t.State()
	if err != nil {
		return nil // a template without a state has no fields to range over
	}
	return checkLoopSlots(t.slots, state, pkg)
}

// checkLoopSlots checks the loops among the slots, and the loops inside them.
func checkLoopSlots(slots []slot, state gosrc.Param, pkg gosrc.Package) error {
	for _, s := range slots {
		if r, ok := s.(rootSlot); ok {
			if err := checkLoopSlots(r.slots, state, pkg); err != nil {
				return err
			}
			continue
		}
		l, ok := s.(loopSlot)
		if !ok {
			continue
		}
		if typ, ok := fieldTypeOf(pkg, state, l.rangeOf); ok && strings.HasPrefix(typ.Text, "map[") {
			return fmt.Errorf("for %s: a range over a map visits it in a fresh order on every render, so range slices.Sorted(maps.Keys(%s)) instead", l.text, l.rangeOf)
		}
		if err := checkLoopSlots(l.slots, state, pkg); err != nil {
			return err
		}
	}
	return nil
}

// fieldTypeOf resolves a path of fields from the state, b.A.B, through the scan.
func fieldTypeOf(pkg gosrc.Package, state gosrc.Param, expr string) (gosrc.TypeRef, bool) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || sel.Path[0] != state.Name {
		return gosrc.TypeRef{}, false
	}
	return pkg.FieldType(state.Type, append(slices.Clone(sel.Path[1:]), sel.Sel)...)
}
