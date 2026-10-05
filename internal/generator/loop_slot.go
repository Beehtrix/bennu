// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bilus/bennu/internal/gosrc"
)

// loopSlot renders a for loop: a row per element, from the body's own statics, slots and code blocks.
type loopSlot struct {
	excerpt          // the header, as written
	vars    []string // the loop's variables
	rangeOf string   // the ranged expression, or nothing for a three-clause loop
	key     string   // the variable holding the row's key
	stream  string   // the stream the loop consumes, or nothing for a keyed loop
	lv      string   // the template's Ctx parameter
	statics []string
	slots   []slot
	codes   []codeBlock
}

func newLoopSlot(header excerpt, f gosrc.For, key, stream, lv string, statics []string, slots []slot, codes []codeBlock) loopSlot {
	return loopSlot{excerpt: header, vars: f.Vars, rangeOf: f.Range, key: key, stream: stream, lv: lv, statics: statics, slots: slots, codes: codes}
}

// header returns the marked header of a stream loop over the batch's items.
//
//	id, user := range u.Users.Items()      marked, s.stream u.Users
//	                  ^^^^^^^^^^^^^^^
//	id, user := range batch_qd4.Items()    the result, over the batch
//	                  ^^^^^^^^^^^^^^^^^
func (s loopSlot) header(marked, batch string) string {
	return strings.Replace(marked, s.stream+".Items()", batch+".Items()", 1)
}

// loopScope is a loop around a row, seen from a component call inside.
type loopScope struct {
	header  excerpt  // the header as written
	vars    []string // the loop's variables
	value   string   // the variable holding the element, or nothing
	rangeOf string   // the ranged expression
	key     string   // the variable holding the row's key
	keyRead bool     // the key's value block came before the parsed node
	stream  string   // the stream the loop consumes, or nothing for a keyed loop
}

func newLoopScope(header excerpt, f gosrc.For, key, stream string) loopScope {
	return loopScope{header: header, vars: f.Vars, value: f.Value, rangeOf: f.Range, key: key, stream: stream}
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
		if c, ok := s.(condSlot); ok {
			for _, b := range c.all() {
				if err := checkLoopSlots(b.slots, state, pkg); err != nil {
					return err
				}
			}
			continue
		}
		if c, ok := s.(componentSlot); ok && c.rowName != "" {
			if err := checkRowElement(c, state, pkg); err != nil {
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

// checkRowElement rejects the address of a loop variable over elements that are not pointers.
//
//	for _, it := range b.Items {                 Items []C
//	       ^^          ^^^^^^^  l.value, l.rangeOf
//	  <div key={ it.ID }>@child(lv, &it)</div>
//	                                ^^^  c.state: the address of the loop's element, a copy
func checkRowElement(c componentSlot, state gosrc.Param, pkg gosrc.Package) error {
	l := c.loops[len(c.loops)-1]
	p, err := gosrc.ParsePrimary(c.state)
	if err != nil || !p.Ptr || p.Rest != "" || l.value == "" || p.Name != l.value {
		return nil
	}
	if typ, ok := fieldTypeOf(pkg, state, l.rangeOf); ok && !pointerElements(typ.Text) {
		return fmt.Errorf("@%s: &%s is the address of a copy of the element, so a handler would change the copy; range over pointers, or pass the element by index", c.callee, p.Name)
	}
	return nil
}

// pointerElements reports whether a slice or array type text has pointer elements.
//
//	[]*C    pointer elements
//	  ^
//	[]C     value elements, so &it is the address of a copy
func pointerElements(text string) bool {
	i := strings.IndexByte(text, ']')
	return strings.HasPrefix(text, "[") && i >= 0 && strings.HasPrefix(text[i+1:], "*")
}

// fieldTypeOf resolves a path of fields from the state, b.A.B, through the scan.
//
//	b.Inner.M
//	^          the state parameter
//	  ^^^^^^^  the fields, looked up in the state's type one by one: map[string]int
func fieldTypeOf(pkg gosrc.Package, state gosrc.Param, expr string) (gosrc.TypeRef, bool) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || sel.Path[0] != state.Name {
		return gosrc.TypeRef{}, false
	}
	return pkg.FieldType(state.Type, append(slices.Clone(sel.Path[1:]), sel.Sel)...)
}
