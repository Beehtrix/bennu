// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"sort"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/read"
	"github.com/bilus/live-templ/templsrc"
)

// handlerBinding is an event's binding to a handler method.
type handlerBinding struct {
	method component.Method // the handler without a component id, such as cell:Inc
	field  string
	sig    gosrc.Signature
	lv     bool // the entry passes lv, also for a method missing from the scan
	fill   string
}

func newHandlerBinding(method component.Method, field string, sig gosrc.Signature, lv bool, fill string) handlerBinding {
	return handlerBinding{method: method, field: field, sig: sig, lv: lv, fill: fill}
}

// event returns the binding's event name, without a component id.
func (h handlerBinding) event() string { return h.method.Key() }

// handlerBindings lists the element's handlers with their signatures and fills.
func (at sourceElement) handlerBindings(state gosrc.Param, pkg gosrc.Package) ([]handlerBinding, error) {
	var list []handlerBinding
	for _, ref := range at.refs {
		typeName, typ, err := ref.receiverType(state, pkg)
		if err != nil {
			return nil, err
		}
		if err := checkFill(state, pkg, ref.target); err != nil {
			return nil, err
		}
		fill := ""
		if ref.target != nil {
			fill = ref.target.field
		}
		sig, found := typ.Method(ref.method)
		recv, err := component.NewReceiver(component.NoID(), typeName)
		if err != nil {
			return nil, err
		}
		method, err := component.NewMethod(recv, ref.method)
		if err != nil {
			return nil, err
		}
		list = append(list, newHandlerBinding(method, ref.field, sig, !found || templsrc.LeadsWithCtx(sig.Params), fill))
	}
	return list, nil
}

// collectHandlerBindings lists the template's handlers, each once,
// sorted by event name.
func collectHandlerBindings(t liveTempl, pkg gosrc.Package) ([]handlerBinding, error) {
	if len(t.sources) == 0 {
		return nil, nil
	}
	state, err := t.State()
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
				return nil, fmt.Errorf("%s.%s and %s.%s: two form fields of type %s are not supported yet", state.Name, prev.field, state.Name, h.field, h.method.Type)
			}
			if ok && prev.fill != h.fill && prev.fill != "" && h.fill != "" {
				return nil, fmt.Errorf("%s is bound on two forms, %s and %s", h.event(), prev.fill, h.fill)
			}
			if ok && prev.fill != h.fill {
				return nil, fmt.Errorf("%s is bound on a form and on another element", h.event())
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

// valueParams returns the parameters a handler takes from phx-value attributes.
func valueParams(sig gosrc.Signature) []gosrc.Param {
	if templsrc.LeadsWithCtx(sig.Params) {
		return sig.Params[1:]
	}
	return sig.Params
}

// bindable reports whether livegen can bind a parameter of this type.
func bindable(typ gosrc.TypeRef) bool {
	return fillable(typ) && !typ.Pointer
}

// fillable reports whether Decode reads a form field of this type, pointer or not.
func fillable(typ gosrc.TypeRef) bool {
	return read.Reads(typ.Name) && typ.Pkg == ""
}

// parses reports whether a phx-value literal can be converted from a string to
// the parameter's type.
func parses(value string, typ gosrc.TypeRef) error {
	return read.Check(typ.Name, value)
}

// valueBindings pairs a handler's value parameters with the element's
// values.
func (at sourceElement) valueBindings(method string, sig gosrc.Signature) ([]valueBinding, error) {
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
	for _, r := range at.refs {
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
	for _, r := range at.refs {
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
	state, err := t.State()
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
	selected := state.Type
	if r.field != "" {
		field, _, err := formTypeOf(state, pkg, r.field)
		if err != nil {
			return "", gosrc.Type{}, fmt.Errorf("live.On(lv, %s): %w", r, err)
		}
		selected = field
	}
	if decl, ok := pkg.DeclaringType(selected, r.method); ok {
		typ, _ := pkg.Type(decl) // DeclaringType found it in the scan
		return decl.Name, typ, nil
	}
	typ, _ := pkg.Type(selected) // zero when the scan did not see it
	return selected.Name, typ, nil
}

// formTypeOf returns the state's field type, which must embed form.Form, and its declarations.
func formTypeOf(state gosrc.Param, pkg gosrc.Package, name string) (gosrc.TypeRef, gosrc.Type, error) {
	field, declared := pkg.FieldType(state.Type, name)
	formType, found := pkg.Type(field)
	if !declared || !found || !formType.Embeds(formPath, "Form") {
		return gosrc.TypeRef{}, gosrc.Type{}, fmt.Errorf("want a field of %s whose type embeds form.Form", state.Name)
	}
	return field, formType, nil
}

// checkFill rejects a decode target unless Decode can read its form.
func checkFill(state gosrc.Param, pkg gosrc.Package, target *decodeTarget) error {
	if target == nil {
		return nil
	}
	if target.receiver != state.Name {
		return fmt.Errorf("live.For(lv, %s.%s): want a field of %s, the state parameter", target.receiver, target.field, state.Name)
	}
	_, formType, err := formTypeOf(state, pkg, target.field)
	if err != nil {
		return fmt.Errorf("live.For(lv, %s.%s): %w", state.Name, target.field, err)
	}
	for _, f := range formType.Fields() {
		if f.Tag("form") != "" && !fillable(f.Type) {
			return fmt.Errorf("%s.%s.%s has type %s, which livegen cannot fill", state.Name, target.field, f.Name, f.Type.Text)
		}
	}
	return nil
}
