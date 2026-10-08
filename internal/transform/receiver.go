// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// formPath identifies the form package for receiver classification.
const formPath = "github.com/bilus/bennu/form"

// RowLvMarker identifies the sugar transform's row receiver lv declarations for the later keys transform.
// sugar puts them before the keyed element because its handler runs with its attributes, before any child.
// They read the row's key variable, so beforeRowLvs puts the later key declaration before these marked blocks.
const RowLvMarker = "/* row lv */"

// ReceiverVar derives a receiver's context variable name from its id.
func ReceiverVar(id string) string {
	return "_lv_" + strings.NewReplacer(".", "_", "~", "_", "/", "_").Replace(id)
}

// IsReceiverVar recognizes a receiver's context variable, optionally wrapped in a Target call.
func IsReceiverVar(expr string) bool {
	if call, err := gosrc.ParseCall(expr); err == nil {
		expr = strings.TrimSuffix(call.Fun, ".Target")
	}
	return strings.HasPrefix(expr, "_lv_")
}

// receiver describes a handler's target expression and context id.
type receiver struct {
	row    *parser.ForExpression // the loop whose row id starts the receiver's id, or nil
	base   string                // the id's text before the path: the row name, or nothing
	path   string                // the field path after the base: Owner, or nothing for the element
	target string                // the expression recorded under the id: &r.Stats, it, it.Owner
}

func newReceiver(row *parser.ForExpression, base, path, target string) receiver {
	return receiver{row: row, base: base, path: path, target: target}
}

// id returns the text the receiver's variable is named after.
func (r receiver) id() string {
	if r.base == "" || r.path == "" {
		return r.base + r.path
	}
	return r.base + "." + r.path
}

// receivers tracks context declarations and receiver recordings in nested scopes.
type receivers struct {
	lv       string
	declared []receiver
	recorded [][]string // the ids recorded so far, one list per open scope
}

func newReceivers(lv string) *receivers {
	return &receivers{lv: lv, recorded: [][]string{nil}}
}

// push opens a scope for receiver recordings.
func (r *receivers) push() { r.recorded = append(r.recorded, nil) }

// pop discards the innermost scope's receiver recordings.
func (r *receivers) pop() { r.recorded = r.recorded[:len(r.recorded)-1] }

// site returns the receiver's lv, with Target at the path's first site.
func (r *receivers) site(rec receiver) string {
	r.declare(rec)
	name := ReceiverVar(rec.id())
	for _, ids := range r.recorded {
		if slices.Contains(ids, rec.id()) {
			return name
		}
	}
	top := len(r.recorded) - 1
	r.recorded[top] = append(r.recorded[top], rec.id())
	return name + ".Target(" + rec.target + ")"
}

// declare registers a receiver's variable, after the row's for an element's field.
func (r *receivers) declare(rec receiver) {
	if rec.row != nil && rec.path != "" {
		r.declare(newReceiver(rec.row, rec.base, "", ""))
	}
	if !slices.ContainsFunc(r.declared, func(d receiver) bool { return d.id() == rec.id() }) {
		r.declared = append(r.declared, rec)
	}
}

// declarations builds the lv declarations of a row, or of the template for nil.
func (r *receivers) declarations(t liveTemplate, row *parser.ForExpression, loops []*parser.ForExpression, at parser.Range) []parser.Node {
	var nodes []parser.Node
	for _, d := range r.declared {
		if d.row != row {
			continue
		}
		text := ReceiverVar(d.id()) + " := "
		switch {
		case row == nil:
			text += r.lv + ".WithID(" + strconv.Quote(d.path) + ")"
		case d.path == "":
			text = RowLvMarker + " " + text + r.lv + ".WithID(" + t.rowIDCall(row, loops) + ")"
		default:
			text = RowLvMarker + " " + text + ReceiverVar(d.base) + ".WithID(" + strconv.Quote(d.path) + ")"
		}
		nodes = append(nodes, goCode(text, at))
	}
	return nodes
}

// rowIDCall builds the livegen.RowID call of a row from the loops' keys.
func (t liveTemplate) rowIDCall(row *parser.ForExpression, loops []*parser.ForExpression) string {
	keys := make([]string, 0, len(loops))
	for _, f := range loops {
		keys = append(keys, KeyVar(f))
		if f == row {
			break
		}
	}
	return templsrc.LivegenPkgName + ".RowID(" + strconv.Quote(t.rowName(loops[0])) + ", " + strings.Join(keys, ", ") + ")"
}

// recordedReceiver identifies a handler's recordable receiver and rejects unsupported loop elements.
func (t liveTemplate) recordedReceiver(method string, pkg gosrc.Package, loops []*parser.ForExpression) (receiver, bool, error) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr || len(t.params) < 2 {
		return receiver{}, false, nil
	}
	root, path := sel.Path[0], sel.Path[1:]
	if root == t.params[1].Name {
		if len(path) == 0 {
			return receiver{}, false, nil
		}
		ref, ok := pkg.FieldType(t.params[1].Type, path...)
		if !ok || !t.recordable(ref, pkg) {
			return receiver{}, false, nil
		}
		return newReceiver(nil, "", strings.Join(path, "."), address(strings.Join(sel.Path, "."), ref)), true, nil
	}
	k := slices.IndexFunc(loops, func(f *parser.ForExpression) bool {
		loop, err := gosrc.ParseFor(f.Expression.Value)
		return err == nil && loop.Value == root
	})
	if k < 0 {
		return receiver{}, false, nil
	}
	if streamsOver(t, loops[k], pkg) {
		return receiver{}, false, fmt.Errorf("%s: a stream row cannot hold a handler on its element, since the server keeps no state for a row", method)
	}
	elem, err := t.elementType(k, loops, pkg)
	if err != nil {
		return receiver{}, false, fmt.Errorf("%s: %w", method, err)
	}
	base := t.rowName(loops[0])
	if len(path) == 0 {
		return newReceiver(loops[k], base, "", root), true, nil
	}
	ref, ok := pkg.FieldType(elem, path...)
	if _, declared := pkg.Type(ref); !ok || !declared {
		return receiver{}, false, nil // a row's form is recorded too, since only its row id routes its events
	}
	return newReceiver(loops[k], base, strings.Join(path, "."), address(strings.Join(sel.Path, "."), ref)), true, nil
}

// recordable reports whether the package declares the type without an embedded form.Form.
func (t liveTemplate) recordable(ref gosrc.TypeRef, pkg gosrc.Package) bool {
	typ, found := pkg.Type(ref)
	return found && !typ.Embeds(formPath, "Form")
}

// address takes a value's address or preserves an existing pointer expression.
func address(expr string, ref gosrc.TypeRef) string {
	if ref.Pointer {
		return expr
	}
	return "&" + expr
}

// elementType resolves a loop's element type, a pointer to a package type.
func (t liveTemplate) elementType(k int, loops []*parser.ForExpression, pkg gosrc.Package) (gosrc.TypeRef, error) {
	header := loops[k].Expression.Value
	loop, err := gosrc.ParseFor(header)
	if err != nil {
		return gosrc.TypeRef{}, err
	}
	collection, err := t.collectionType(loop.Range, k, loops, pkg)
	if err != nil {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: %w", header, err)
	}
	elem, ok := gosrc.ElemType(collection)
	if !ok {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: a handler on the element needs a range over a slice", header)
	}
	if !elem.Pointer {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: %s is a copy of the element, so range over pointers for a handler on it", header, loop.Value)
	}
	if _, found := pkg.Type(elem); !found {
		return gosrc.TypeRef{}, fmt.Errorf("for %s: a handler on the element needs an element type of this package", header)
	}
	return elem, nil
}

// collectionType resolves a collection's field path from the state or an outer loop's element.
func (t liveTemplate) collectionType(rangeOf string, k int, loops []*parser.ForExpression, pkg gosrc.Package) (gosrc.TypeRef, error) {
	sel, err := gosrc.ParseSelector(rangeOf)
	if err != nil || sel.Ptr {
		return gosrc.TypeRef{}, fmt.Errorf("a handler on the element needs a range over a field, not %s", rangeOf)
	}
	path := append(slices.Clone(sel.Path[1:]), sel.Sel)
	if len(t.params) > 1 && sel.Path[0] == t.params[1].Name {
		ref, ok := pkg.FieldType(t.params[1].Type, path...)
		if !ok {
			return gosrc.TypeRef{}, fmt.Errorf("the package does not declare the type of %s", rangeOf)
		}
		return ref, nil
	}
	for j := range k {
		if loop, err := gosrc.ParseFor(loops[j].Expression.Value); err == nil && loop.Value == sel.Path[0] {
			elem, err := t.elementType(j, loops, pkg)
			if err != nil {
				return gosrc.TypeRef{}, err
			}
			ref, ok := pkg.FieldType(elem, path...)
			if !ok {
				return gosrc.TypeRef{}, fmt.Errorf("the package does not declare the type of %s", rangeOf)
			}
			return ref, nil
		}
	}
	return gosrc.TypeRef{}, fmt.Errorf("a handler on the element needs a range over a field, not %s", rangeOf)
}

// elementPath finds the argument's loop and field path, accepting an element variable or indexed collection.
func (t liveTemplate) elementPath(arg string, loops []*parser.ForExpression) (int, string, bool) {
	p, err := gosrc.ParsePrimary(arg)
	if err != nil {
		return 0, "", false
	}
	for k := len(loops) - 1; k >= 0; k-- {
		loop, err := gosrc.ParseFor(loops[k].Expression.Value)
		if err != nil {
			continue
		}
		if loop.Value != "" && p.Name == loop.Value && !strings.ContainsAny(p.Rest, "([") {
			return k, strings.TrimPrefix(p.Rest, "."), true
		}
		if element, ok := t.indexedElement(loop, p); ok && !strings.ContainsAny(element, "([") {
			return k, strings.TrimPrefix(element, "."), true
		}
	}
	return 0, "", false
}

// indexedElement extracts the path after a state collection indexed by the loop's index variable.
func (t liveTemplate) indexedElement(loop gosrc.For, p gosrc.Primary) (string, bool) {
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
