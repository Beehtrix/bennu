// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"sort"

	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/read"
)

// handlerBinding is an event's binding to a handler method.
type handlerBinding struct {
	typeName string
	field    string
	method   string
	sig      gosrc.Signature
}

func newHandlerBinding(typeName, field, method string, sig gosrc.Signature) handlerBinding {
	return handlerBinding{typeName: typeName, field: field, method: method, sig: sig}
}

// event is the binding's event name, without instance ids.
func (h handlerBinding) event() string { return h.typeName + ":" + h.method }

// handlerBindings lists the element's handlers with their signatures.
func (at sourceElement) handlerBindings(state gosrc.Param, pkg gosrc.Package) ([]handlerBinding, error) {
	var list []handlerBinding
	for _, ref := range at.targets {
		typeName, typ, err := ref.receiverType(state, pkg)
		if err != nil {
			return nil, err
		}
		sig, _ := typ.Method(ref.method)
		list = append(list, newHandlerBinding(typeName, ref.field, ref.method, sig))
	}
	return list, nil
}

// collectHandlerBindings lists the template's handlers, each once,
// sorted by event name.
func collectHandlerBindings(t liveTempl, pkg gosrc.Package) ([]handlerBinding, error) {
	if len(t.sources) == 0 {
		return nil, nil
	}
	state, err := t.stateParam()
	if err != nil {
		return nil, err
	}
	seen := map[string]handlerBinding{}
	var list []handlerBinding
	for _, at := range t.sources {
		bindings, err := at.handlerBindings(state, pkg)
		if err != nil {
			return nil, err
		}
		for _, h := range bindings {
			prev, ok := seen[h.event()]
			if ok && prev.field != h.field {
				return nil, fmt.Errorf("%s.%s and %s.%s: two form fields of type %s are not supported yet", state.Name, prev.field, state.Name, h.field, h.typeName)
			}
			if ok {
				continue
			}
			seen[h.event()] = h
			list = append(list, h)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].event() < list[j].event() })
	return list, nil
}

// valueBinding is a value's binding to a handler parameter on one
// element.
type valueBinding struct {
	element string
	method  string
	param   gosrc.Param
	value   phxValue
}

func newValueBinding(element, method string, param gosrc.Param, value phxValue) valueBinding {
	return valueBinding{element: element, method: method, param: param, value: value}
}

// valueParams is the parameters a handler takes from phx-value
// attributes.
func valueParams(sig gosrc.Signature) []gosrc.Param {
	if len(sig.Params) == 0 {
		return nil
	}
	return sig.Params[1:]
}

// bindable reports whether livegen can bind a parameter of this type.
func bindable(typ gosrc.TypeRef) bool {
	return read.Reads(typ.Name) && !typ.Pointer && typ.Pkg == ""
}

// parses reports whether a phx-value literal can be converted from a string to
// the parameter's type.
func parses(value string, typ gosrc.TypeRef) error {
	return read.Check(typ.Name, value)
}

// valueBindings pairs a handler's value parameters with the element's
// values.
func (at sourceElement) valueBindings(method string, sig gosrc.Signature) ([]valueBinding, error) {
	if len(sig.Params) == 0 || sig.Params[0].Type != ctxType {
		return nil, fmt.Errorf("%s: the first parameter must be lv live.Ctx", method)
	}
	var list []valueBinding
	for _, p := range valueParams(sig) {
		if !bindable(p.Type) {
			return nil, fmt.Errorf("%s: parameter %s has type %s, which livegen cannot bind", method, p.Name, p.Type.Text)
		}
		v, ok := at.values[p.Name]
		if !ok {
			return nil, fmt.Errorf("<%s>: %s wants phx-value-%s", at.name, method, p.Name)
		}
		if !v.dynamic {
			if err := parses(v.literal, p.Type); err != nil {
				return nil, fmt.Errorf("<%s phx-value-%s=%q>: %s wants %s", at.name, p.Name, v.literal, method, p.Type.Text)
			}
		}
		list = append(list, newValueBinding(at.name, method, p, v))
	}
	return list, nil
}

// reportUnusedValues rejects a value no handler uses, once every handler
// is seen.
func (at sourceElement) reportUnusedValues(state gosrc.Param, pkg gosrc.Package, used map[string]bool) error {
	for _, r := range at.targets {
		_, typ, err := r.receiverType(state, pkg)
		if err != nil {
			return nil
		}
		if _, found := typ.Method(r.method); !found {
			return nil
		}
	}
	keys := make([]string, 0, len(at.values))
	for k := range at.values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !used[k] {
			return fmt.Errorf("<%s>: no handler takes phx-value-%s", at.name, k)
		}
	}
	return nil
}

// collectValueBindings lists the element's value bindings for the
// handlers the scan saw.
func (at sourceElement) collectValueBindings(state gosrc.Param, pkg gosrc.Package) ([]valueBinding, error) {
	used := map[string]bool{}
	var list []valueBinding
	for _, r := range at.targets {
		_, typ, err := r.receiverType(state, pkg)
		if err != nil {
			return nil, err
		}
		sig, found := typ.Method(r.method)
		if !found {
			continue
		}
		bound, err := at.valueBindings(r.method, sig)
		if err != nil {
			return nil, err
		}
		for _, b := range bound {
			used[b.param.Name] = true
		}
		list = append(list, bound...)
	}
	return list, at.reportUnusedValues(state, pkg, used)
}

// collectValueBindings lists the template's value bindings, checked
// against the state type.
func collectValueBindings(t liveTempl, pkg gosrc.Package) ([]valueBinding, error) {
	state, err := t.stateParam()
	if err != nil {
		return nil, err
	}
	var list []valueBinding
	for _, at := range t.sources {
		bound, err := at.collectValueBindings(state, pkg)
		if err != nil {
			return nil, err
		}
		list = append(list, bound...)
	}
	return list, nil
}

// formPath is the import path of the form package.
const formPath = "github.com/bilus/live-templ/form"

// receiverType names the handler method's receiver type and returns its declarations.
func (r handlerRef) receiverType(state gosrc.Param, pkg gosrc.Package) (string, gosrc.Type, error) {
	if r.receiver != state.Name {
		return "", gosrc.Type{}, fmt.Errorf("live.On(lv, %s): want a method of %s, the state parameter", r, state.Name)
	}
	typ, _ := pkg.Type(state.Type) // zero when the scan did not see it
	if r.field == "" {
		return state.Type.Name, typ, nil
	}
	field, declared := typ.Field(r.field)
	formType, found := pkg.Type(field.Type)
	if !declared || !found || !formType.Embeds(formPath, "Form") {
		return "", gosrc.Type{}, fmt.Errorf("live.On(lv, %s): want a field of %s whose type embeds form.Form", r, state.Name)
	}
	return field.Type.Name, formType, nil
}
