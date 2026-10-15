// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/internal/transform"
)

// sourceElement is an element with livegen.On calls, or a conditional attribute's branch.
type sourceElement struct {
	name   string
	values map[string]phxValue
	refs   []handlerRef
	conds  [][2]sourceElement // the then and else branches of each conditional attribute
	inputs []groupInput       // inputs records the form's checkboxes and radios
}

// newSourceElement rejects a phx-value key in two lists that may render together.
func newSourceElement(name string, values map[string]phxValue, refs []handlerRef, conds [][2]sourceElement, inputs []groupInput) (sourceElement, error) {
	at := sourceElement{name: name, values: values, refs: refs, conds: conds, inputs: inputs}
	if _, err := at.valueKeys(); err != nil {
		return sourceElement{}, err
	}
	return at, nil
}

// handlers returns the handlers of the element and of its branches.
func (at sourceElement) handlers() []handlerRef {
	refs := slices.Clone(at.refs)
	for _, c := range at.conds {
		for _, branch := range c {
			refs = append(refs, branch.handlers()...)
		}
	}
	return refs
}

// phxValue is a phx-value attribute's value, a literal or an expression.
type phxValue struct {
	literal string
	expr    excerpt
	dynamic bool
}

// phxLiteral is a value written as text.
func phxLiteral(text string) phxValue { return phxValue{literal: text} }

// phxExpression is a value written as an expression, which fills a slot.
func phxExpression(f excerpt) phxValue { return phxValue{expr: f, dynamic: true} }

// same reports whether w repeats v: the same literal, or the same expression.
func (v phxValue) same(w phxValue) bool {
	return v.dynamic == w.dynamic && v.literal == w.literal &&
		strings.TrimSpace(v.expr.text) == strings.TrimSpace(w.expr.text)
}

// phxValues holds an element's phx-value attributes by key, one value per key.
type phxValues map[string]phxValue

// add records v under key, or fails when the key holds another value.
func (vs phxValues) add(element, key string, v phxValue) error {
	if prev, ok := vs[key]; ok && !prev.same(v) {
		return fmt.Errorf("<%s>: phx-value-%s has two values, and the browser keeps only the first", element, key)
	}
	vs[key] = v
	return nil
}

// handlerRef is a livegen.On call's method, with the path to its receiver.
type handlerRef struct {
	event, receiver, field, method string
	target                         *decodeTarget
	recorded                       bool     // receiver recorded by the sugar under its id
	typePath                       []string // fields from the state, with [] for element steps
	ids                            []string // the literal WithID segments on lv, which prefix the event
	call                           *handlerCall
}

func newHandlerRef(event, receiver, field, method string, target *decodeTarget, ids []string, call *handlerCall) handlerRef {
	return handlerRef{event: event, receiver: receiver, field: field, method: method, target: target, ids: ids, call: call}
}

// newRecordedHandlerRef creates a handler reference with a recorded receiver's field path and form.
func newRecordedHandlerRef(event, receiver, path, method string, target *decodeTarget, call *handlerCall) handlerRef {
	return handlerRef{event: event, receiver: receiver, field: path, method: method, target: target, recorded: true, call: call}
}

// typed returns a handler reference with its receiver's type path from the state.
func (r handlerRef) typed(typePath []string) handlerRef {
	r.typePath = typePath
	return r
}

// String is the method expression from the livegen.On call.
//
//	s.Profile.Changed    receiver, field and method, with dots between
//	^ ^^^^^^^ ^^^^^^^
//	s.Save               the same without a field
//	^ ^^^^
func (r handlerRef) String() string {
	if r.field == "" {
		return r.receiver + "." + r.method
	}
	return r.receiver + "." + r.field + "." + r.method
}

// parseHandlerCallArgs splits a livegen.On call's arguments: lv and
// the method, with the key between them in a completed call.
//
//	livegen.On(lv, c.Inc)              livegen.On(lv, "C:Inc", c.Inc)
//	           ^^  ^^^^^                          ^^           ^^^^^
//	           lv  method                         lv           method
func parseHandlerCallArgs(call gosrc.Call) (lv, method string, ok bool) {
	switch len(call.Args) {
	case 2, 3:
		return call.Args[0], call.Args[len(call.Args)-1], true
	}
	return "", "", false
}

// handlerRefOf reads a livegen.On call's handler with its decode target.
//
//	livegen.On(lv, s.Profile.Changed)                    lv first; receiver s, field Profile, method Changed
//	        ^^  ^ ^^^^^^^ ^^^^^^^
//	livegen.On(_lv_Stats.Target(&r.Stats), r.Stats.Hit)  recorded: a receiver variable first; r, Stats, Hit
//	        ^^^^^^^^^^^^^^^^^^^^^^^^^^  ^^^^^^^^^^^
func handlerRefOf(element, event string, attr *parser.ExpressionAttribute, lv string, target *decodeTarget) (handlerRef, error) {
	expr := attr.Expression.Value
	call, err := gosrc.ParseCall(expr)
	first, method, ok := parseHandlerCallArgs(call)
	if err != nil || !strings.HasSuffix(call.Fun, ".On") || !ok {
		return handlerRef{}, fmt.Errorf("%s: internal error: want a livegen.On(%s, method) call", expr, lv)
	}
	on := newHandlerCall(attr, first, method)
	first, ids := literalIDs(first)
	if first != lv && (len(ids) > 0 || !transform.IsReceiverVar(first)) {
		return handlerRef{}, fmt.Errorf("%s: want %s, the template's first parameter, first", expr, lv)
	}
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state, of a form field in it, or of a loop's element", expr)
	}
	own := newDecodeTarget(sel.Path[0], strings.Join(sel.Path[1:], "."))
	decodeInto, err := decodeTargetFor(element, event, own, target)
	if err != nil {
		return handlerRef{}, fmt.Errorf("%s: %w", expr, err)
	}
	if first != lv {
		return newRecordedHandlerRef(event, own.receiver, own.field, sel.Sel, decodeInto, on), nil
	}
	return newHandlerRef(event, own.receiver, own.field, sel.Sel, decodeInto, ids, on), nil
}

// literalIDs separates the WithID calls with a literal id from the lv they extend.
//
//	lv.WithID("Billing")          lv, ids Billing
//	lv.WithID(livegen.RowID(…))   the call itself, no ids: an id from an expression
func literalIDs(first string) (string, []string) {
	var ids []string
	for {
		call, err := gosrc.ParseCall(first)
		if err != nil || len(call.Args) != 1 {
			return first, ids
		}
		base, isWithID := strings.CutSuffix(call.Fun, ".WithID")
		id, err := gosrc.ParseStringLiteral(call.Args[0])
		if !isWithID || err != nil {
			return first, ids
		}
		ids = append([]string{id}, ids...)
		first = base
	}
}

// decodeTarget is the state field for a form event's decoded inputs.
type decodeTarget struct{ receiver, field string }

func newDecodeTarget(receiver, field string) decodeTarget {
	return decodeTarget{receiver: receiver, field: field}
}

// decodeTargetOf reads the form field out of the livegen.For call the sugar wrote.
//
//	livegen.For(lv, &t.Edit, _form.Sync)                         receiver t, field Edit
//	            ^^   ^ ^^^^
//	livegen.For(lv.WithID("Profile"), &s.Profile, _form.Sync)   receiver s, field Profile, with an id on lv
func decodeTargetOf(expr, lv string) (decodeTarget, error) {
	call, err := gosrc.ParseCall(expr)
	if err != nil || !isFormCall(expr) || len(call.Args) != 3 {
		return decodeTarget{}, fmt.Errorf("%s: internal error: want a livegen.For(%s, &field, sync) call", expr, lv)
	}
	if base, _ := literalIDs(call.Args[0]); base != lv {
		return decodeTarget{}, fmt.Errorf("%s: want %s, the template's first parameter, first", expr, lv)
	}
	sel, err := gosrc.ParseSelector(call.Args[1])
	if err != nil || !sel.Ptr || len(sel.Path) == 0 {
		return decodeTarget{}, fmt.Errorf("%s: want a pointer to a field of the template's state, or of a loop's element", expr)
	}
	return newDecodeTarget(sel.Path[0], strings.Join(append(sel.Path[1:], sel.Sel), ".")), nil
}

// isFormCall reports whether the expression is a livegen.For call.
//
//	<form for={ livegen.For(lv, &s.MyForm, _form.Sync) }>   a livegen.For call
//	            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
//	<label for={ id }>x</label>                            not one: a plain for attribute, a text slot
func isFormCall(expr string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && call.Fun == templsrc.LivegenPkgName+".For"
}

// valueKeys returns the element's phx-value keys. Only then and else may share one.
func (at sourceElement) valueKeys() (map[string]bool, error) {
	keys := map[string]bool{}
	for k := range at.values {
		keys[k] = true
	}
	for _, c := range at.conds {
		inCond := map[string]bool{}
		for _, branch := range c {
			branchKeys, err := branch.valueKeys()
			if err != nil {
				return nil, err
			}
			maps.Copy(inCond, branchKeys)
		}
		for _, k := range slices.Sorted(maps.Keys(inCond)) {
			if keys[k] {
				return nil, fmt.Errorf("<%s>: phx-value-%s may render twice, and the browser keeps only the first", at.name, k)
			}
			keys[k] = true
		}
	}
	return keys, nil
}

// decodeTargetFor is the field for a form event's inputs, nil for other events.
//
//	<form for={ livegen.For(lv, &s.MyForm, _form.Sync) } phx-submit={ livegen.On(lv, s.Save) }>   target, from for: s.MyForm
//	 ^^^^                                      ^^^^^^
//	<form phx-change={ livegen.On(lv, s.MyForm.Validate) }>                       own, the method's field: s.MyForm
//	 ^^^^     ^^^^^^               ^^^^^^^^
//	<button phx-click={ livegen.On(lv, s.MyForm.Validate) }>                      nil, not a form's change or submit
func decodeTargetFor(element, event string, own decodeTarget, target *decodeTarget) (*decodeTarget, error) {
	if element != "form" || (event != "change" && event != "submit") {
		return nil, nil
	}
	if target != nil && own.field != "" && own.field != target.field {
		return nil, fmt.Errorf("for names %s, but the handler is a method of %s", target.field, own.field)
	}
	if target != nil {
		return target, nil
	}
	if own.field == "" {
		return nil, nil
	}
	return &own, nil
}
