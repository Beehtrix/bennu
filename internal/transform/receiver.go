// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
)

// RowLvMarker identifies the sugar transform's row receiver lv declarations for the later keys transform.
// sugar puts them before the keyed element because its handler runs with its attributes, before any child.
// They read the row's key variable, so beforeRowLvs puts the later key declaration before these marked blocks.
const RowLvMarker = "/* row lv */"

// receiver describes a handler's target expression and context id.
type receiver struct {
	row    *rowScope // the row whose id starts the receiver's id, or nil
	base   string    // the row's static path, or nothing
	path   string    // the field path after the base: Owner, or nothing for the element
	target string    // the expression recorded under the id: &r.Stats, it, it.Owner
}

func newReceiver(row *rowScope, base, path, target string) receiver {
	return receiver{row: row, base: base, path: path, target: target}
}

// id returns the text that identifies the receiver among the template's.
func (r receiver) id() string {
	if r.base == "" || r.path == "" {
		return r.base + r.path
	}
	return r.base + "." + r.path
}

// receiverVars are the receiver variables of one scope, in declaration order.
type receiverVars struct {
	declared []receiver
	names    map[string]string // each receiver's variable, by its id
}

func newReceiverVars() receiverVars {
	return receiverVars{names: map[string]string{}}
}

// siteLv returns a handler's lv for a recorded receiver: the receiver's variable,
// with Target at the variable's first site on the scope's path.
func siteLv(sc scope, rec receiver) string {
	name := declareLv(sc.template(), rec)
	for s := sc; s != nil; s = s.parent() {
		if s.recorded()[name] {
			return name
		}
	}
	for s := sc; ; s = s.parent() {
		if records := s.recorded(); records != nil {
			records[name] = true // a form records in the scope around it
			break
		}
	}
	return name + ".Target(" + rec.target + ")"
}

// declareLv returns a receiver's variable, declared in its row, or in the template for a field
// of the state, and numbered across the template. A field of a row's element comes after the
// element's own variable.
func declareLv(t *templateScope, rec receiver) string {
	vars := &t.vars
	if rec.row != nil {
		if rec.path != "" {
			declareLv(t, newReceiver(rec.row, rec.base, "", ""))
		}
		vars = &rec.row.vars
	}
	if name, ok := vars.names[rec.id()]; ok {
		return name
	}
	t.lvCount++
	name := "_lv_" + strconv.Itoa(t.lvCount)
	vars.declared = append(vars.declared, rec)
	vars.names[rec.id()] = name
	return name
}

// lvDeclarations builds the declarations of the template's receiver variables, for its top.
func (t *templateScope) lvDeclarations(at parser.Range) []parser.Node {
	var nodes []parser.Node
	for _, d := range t.vars.declared {
		nodes = append(nodes, goCode(t.vars.names[d.id()]+" := "+withSteps(t.lv, fieldSteps(d.path)), at))
	}
	return nodes
}

// lvDeclarations builds the declarations of the row's receiver variables, for the row's start.
func (r *rowScope) lvDeclarations(at parser.Range) ([]parser.Node, error) {
	var nodes []parser.Node
	for _, d := range r.vars.declared {
		text := RowLvMarker + " " + r.vars.names[d.id()] + " := "
		if d.path == "" {
			rowLv, err := r.lv()
			if err != nil {
				return nil, err
			}
			text += rowLv
		} else {
			text += withSteps(r.vars.names[d.base], fieldSteps(d.path))
		}
		nodes = append(nodes, goCode(text, at))
	}
	return nodes, nil
}

// recordedReceiver identifies a handler's recordable receiver and rejects unsupported loop elements.
func recordedReceiver(method string, sc scope, pkg gosrc.Package) (receiver, bool, error) {
	t := sc.template()
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr || len(t.params) < 2 {
		return receiver{}, false, nil
	}
	root, path := sel.Path[0], sel.Path[1:]
	sym, ok := resolve(sc, root)
	switch {
	case ok && sym.kind == stateSymbol:
		if len(path) == 0 {
			return receiver{}, false, nil
		}
		ref, ok := pkg.TypeAt(sym.typ, path...)
		if !ok || !t.recordable(ref, pkg) {
			return receiver{}, false, nil
		}
		return newReceiver(nil, "", strings.Join(path, "."), address(strings.Join(sel.Path, "."), ref)), true, nil
	case !ok || sym.kind != elementSymbol:
		return receiver{}, false, nil
	}
	r := sym.row
	if streamsOver(t, r.loop, pkg) {
		return receiver{}, false, fmt.Errorf("%s: a stream row cannot hold a handler on its element, since the server keeps no state for a row", method)
	}
	if sym.typErr != nil {
		return receiver{}, false, fmt.Errorf("%s: %w", method, sym.typErr)
	}
	steps, err := r.rowPath()
	if err != nil {
		return receiver{}, false, fmt.Errorf("%s: %w", method, err)
	}
	base := staticText(steps)
	if len(path) == 0 {
		return newReceiver(r, base, "", root), true, nil
	}
	ref, ok := pkg.TypeAt(sym.typ, path...)
	if _, declared := pkg.Type(ref); !ok || !declared {
		return receiver{}, false, nil // a row's form is recorded too, since only its row id routes its events
	}
	return newReceiver(r, base, strings.Join(path, "."), address(strings.Join(sel.Path, "."), ref)), true, nil
}

// recordable reports a declared type of the package, a form struct included.
func (t *templateScope) recordable(ref gosrc.TypeRef, pkg gosrc.Package) bool {
	_, found := pkg.Type(ref)
	return found
}

// address takes a value's address or preserves an existing pointer expression.
func address(expr string, ref gosrc.TypeRef) string {
	if ref.Pointer {
		return expr
	}
	return "&" + expr
}

// elementType resolves a row's element type, a pointer to a package type.
func elementType(r *rowScope, pkg gosrc.Package) (gosrc.TypeRef, error) {
	header := r.loop.Expression.Value
	collection, err := collectionType(r.header.Range, r.up, pkg)
	if err != nil {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: %w", header, err)
	}
	elem, ok := collection.Elem()
	if !ok {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: a handler on the element needs a range over a slice", header)
	}
	if !elem.Pointer {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: %s is a copy of the element, so range over pointers for a handler on it", header, r.header.Value)
	}
	if _, found := pkg.Type(elem); !found {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: a handler on the element needs an element type of this package", header)
	}
	return elem, nil
}

// collectionType resolves a collection's field path from the state or an outer loop's element.
func collectionType(rangeOf string, sc scope, pkg gosrc.Package) (gosrc.TypeRef, error) {
	sel, err := gosrc.ParseSelector(rangeOf)
	if err != nil || sel.Ptr {
		return gosrc.TypeRef{}, fmt.Errorf("a handler on the element needs a range over a field, not %s", rangeOf)
	}
	sym, ok := resolve(sc, sel.Path[0])
	if !ok || sym.kind != stateSymbol && sym.kind != elementSymbol {
		return gosrc.TypeRef{}, fmt.Errorf("a handler on the element needs a range over a field, not %s", rangeOf)
	}
	if sym.typErr != nil {
		return gosrc.TypeRef{}, sym.typErr
	}
	ref, ok := pkg.TypeAt(sym.typ, append(slices.Clone(sel.Path[1:]), sel.Sel)...)
	if !ok {
		return gosrc.TypeRef{}, fmt.Errorf("the package does not declare the type of %s", rangeOf)
	}
	return ref, nil
}

// elementOf finds the row whose element an argument names, with the field path after it:
// the element's variable, or the state's collection indexed by the loop's index.
func elementOf(arg string, sc scope) (*rowScope, string, bool) {
	p, err := gosrc.ParsePrimary(arg)
	if err != nil {
		return nil, "", false
	}
	t := sc.template()
	for r := sc.row(); r != nil; r = r.up.row() {
		if r.header.Value != "" && p.Name == r.header.Value && !strings.ContainsAny(p.Rest, "([") {
			return r, strings.TrimPrefix(p.Rest, "."), true
		}
		if element, ok := t.indexedElement(r.header, p); ok && !strings.ContainsAny(element, "([") {
			return r, strings.TrimPrefix(element, "."), true
		}
	}
	return nil, "", false
}

// indexedElement extracts the path after a state collection indexed by the loop's index variable.
func (t *templateScope) indexedElement(loop gosrc.For, p gosrc.Primary) (string, bool) {
	if loop.Index == "" || len(t.params) < 2 {
		return "", false
	}
	r, err := gosrc.ParsePrimary(loop.Range)
	if err != nil || r.Name != p.Name || r.Name != t.params[1].Name {
		return "", false
	}
	return strings.CutPrefix(p.Rest, r.Rest+"["+loop.Index+"]")
}

// keyedElement finds the loop body's top-level element with a key attribute, or returns nil.
func keyedElement(f *parser.ForExpression) *parser.Element {
	for _, n := range f.Children {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		for _, a := range el.Attributes {
			if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "key" {
				return el
			}
		}
	}
	return nil
}
