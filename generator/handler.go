// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bilus/live-templ/gosrc"
)

// sourceElement is an element with live.On calls, or a conditional attribute's branch.
type sourceElement struct {
	name   string
	values map[string]phxValue
	refs   []handlerRef
	conds  [][2]sourceElement // the then and else branches of each conditional attribute
}

// newSourceElement rejects a phx-value key in two lists that may render together.
func newSourceElement(name string, values map[string]phxValue, refs []handlerRef, conds [][2]sourceElement) (sourceElement, error) {
	at := sourceElement{name: name, values: values, refs: refs, conds: conds}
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

// handlerRef is a live.On call's method, with the path to its receiver.
type handlerRef struct {
	event, receiver, field, method string
	target                         *decodeTarget
}

func newHandlerRef(event, receiver, field, method string, target *decodeTarget) handlerRef {
	return handlerRef{event: event, receiver: receiver, field: field, method: method, target: target}
}

// String is the method expression from the live.On call.
func (r handlerRef) String() string {
	if r.field == "" {
		return r.receiver + "." + r.method
	}
	return r.receiver + "." + r.field + "." + r.method
}

// parseHandlerCallArgs splits a live.On call's arguments: lv and
// the method, false otherwise.
func parseHandlerCallArgs(call gosrc.Call) (lv, method string, ok bool) {
	if len(call.Args) != 2 {
		return "", "", false
	}
	return call.Args[0], call.Args[1], true
}

// handlerRefOf reads a live.On call's handler with its decode target.
func handlerRefOf(element, event, expr, lv string, target *decodeTarget) (handlerRef, error) {
	call, err := gosrc.ParseCall(expr)
	first, method, ok := parseHandlerCallArgs(call)
	if err != nil || !strings.HasSuffix(call.Fun, ".On") || !ok {
		return handlerRef{}, fmt.Errorf("%s: want a live.On(%s, method) call", expr, lv)
	}
	if first != lv {
		return handlerRef{}, fmt.Errorf("%s: want %s, the template's first parameter, first", expr, lv)
	}
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr || len(sel.Path) > 2 {
		return handlerRef{}, fmt.Errorf("%s: want a method of the template's state, or of a form field in it", expr)
	}
	field := ""
	if len(sel.Path) == 2 {
		field = sel.Path[1]
	}
	decodeInto, err := decodeTargetFor(element, event, newDecodeTarget(sel.Path[0], field), target)
	if err != nil {
		return handlerRef{}, fmt.Errorf("%s: %w", expr, err)
	}
	return newHandlerRef(event, sel.Path[0], field, sel.Sel, decodeInto), nil
}

// decodeTarget is the state field for a form event's decoded inputs.
type decodeTarget struct{ receiver, field string }

func newDecodeTarget(receiver, field string) decodeTarget {
	return decodeTarget{receiver: receiver, field: field}
}

// decodeTargetOf reads the form field out of a live.For call with the template's lv.
func decodeTargetOf(expr, lv string) (decodeTarget, error) {
	call, err := gosrc.ParseCall(expr)
	if err != nil || !strings.HasSuffix(call.Fun, ".For") || len(call.Args) != 2 {
		return decodeTarget{}, fmt.Errorf("%s: want a live.For(%s, field) call", expr, lv)
	}
	if call.Args[0] != lv {
		return decodeTarget{}, fmt.Errorf("%s: want %s, the template's first parameter, first", expr, lv)
	}
	sel, err := gosrc.ParseSelector(call.Args[1])
	if err != nil || len(sel.Path) != 1 {
		return decodeTarget{}, fmt.Errorf("%s: want a field of the template's state", expr)
	}
	return newDecodeTarget(sel.Path[0], sel.Sel), nil
}

// isFormCall reports whether the expression is a live.For call.
func isFormCall(expr string) bool {
	call, err := gosrc.ParseCall(expr)
	return err == nil && strings.HasSuffix(call.Fun, ".For")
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
