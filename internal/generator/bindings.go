// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/read"
	"github.com/bilus/bennu/internal/templsrc"
	"github.com/bilus/bennu/livegen"
)

// handlerBinding is an event's binding to a handler method.
type handlerBinding struct {
	template         string // the binding's template, such as cell
	key              string // the table's key, the receiver's type and the method, such as cell:Inc
	typ              string // the receiver's base type name
	method           string // the method's name
	field            string
	sig              gosrc.Signature
	lv               bool // the entry passes lv, also for a method missing from the scan
	fill             string
	receiverRecorded bool // binding belongs to the recorded receiver's table
}

func newHandlerBinding(template, key, typ, method, field string, sig gosrc.Signature, lv bool, fill string) handlerBinding {
	return handlerBinding{template: template, key: key, typ: typ, method: method, field: field, sig: sig, lv: lv, fill: fill}
}

// newRecordedHandlerBinding creates a binding for the recorded receiver's dispatch table.
func newRecordedHandlerBinding(template, key, typ, method string, sig gosrc.Signature, lv bool, fill string) handlerBinding {
	return handlerBinding{template: template, key: key, typ: typ, method: method, sig: sig, lv: lv, fill: fill, receiverRecorded: true}
}

// fillReceiver is the fill of an entry whose receiver is the form it decodes.
const fillReceiver = "*"

// formPtr returns a pointer to the form the entry on recv decodes, or empty without one.
func (h handlerBinding) formPtr(recv string) string {
	switch h.fill {
	case "":
		return ""
	case fillReceiver:
		return recv
	}
	return "&" + recv + "." + h.fill
}

// event returns the binding's event name, without a component id.
//
//	"profile:Changed": func(lv bennu.Ctx, e_qd1 livegen.Event) error {
//	 ^^^^^^^ ^^^^^^^
//	 type    method   the receiver's type, not the field's name Profile
func (h handlerBinding) event() string { return h.key }

// handlerBindings lists the handlers of the template's element with their signatures and fills.
func (at sourceElement) handlerBindings(template, bennuName string, state gosrc.Param, pkg gosrc.Package, structs formstruct.Structs) ([]handlerBinding, error) {
	var list []handlerBinding
	for _, ref := range at.handlers() {
		base, typ, err := ref.receiverType(state, pkg, structs)
		if err != nil {
			return nil, err
		}
		if err := checkFill(state, pkg, structs, ref, at.inputs); err != nil {
			return nil, err
		}
		sig, found := typ.Method(ref.method)
		key, err := ref.entryKey(base)
		if err != nil {
			return nil, fmt.Errorf("phx-%s={ %s }: %w", ref.event, ref, err)
		}
		passLv := !found || templsrc.LeadsWithCtx(sig.Params)
		callKey, err := livegen.EntryKey(base, ref.method)
		if err != nil {
			return nil, fmt.Errorf("phx-%s={ %s }: %w", ref.event, ref, err)
		}
		ref.call.complete(callKey, witnessSig(bennuName, sig, found, passLv))
		if ref.recorded {
			list = append(list, newRecordedHandlerBinding(template, key, base, ref.method, sig, passLv, ref.recordedFill()))
			continue
		}
		fill := ""
		if ref.target != nil {
			fill = ref.target.field
		}
		list = append(list, newHandlerBinding(template, key, base, ref.method, ref.field, sig, passLv, fill))
	}
	return list, nil
}

// witnessSig is the method's type for livegen.Method: the dispatch entry's arguments.
//
//	Set(lv bennu.Ctx, n int)   func(bennu.Ctx, int)
//	Set(n int)                 func(int)
//	missing from the scan      func(bennu.Ctx), as the entry assumes
func witnessSig(bennuName string, sig gosrc.Signature, found, passLv bool) string {
	if !found {
		return "func(" + bennuName + ".Ctx)"
	}
	var types []string
	params := sig.Params
	if passLv {
		types, params = []string{bennuName + ".Ctx"}, params[1:]
	}
	for _, p := range params {
		types = append(types, p.Type.Text)
	}
	return "func(" + strings.Join(types, ", ") + ")"
}

// entryKey is the handler's table key: the WithID segments, then the receiver's type and the method.
func (r handlerRef) entryKey(base string) (string, error) {
	key, err := livegen.EntryKey(base, r.method)
	if err != nil {
		return "", err
	}
	for i := len(r.ids) - 1; i >= 0; i-- {
		if _, err := livegen.NewComponentID(r.ids[i]); err != nil {
			return "", err
		}
		key = r.ids[i] + "/" + key
	}
	return key, nil
}

// recordedFill is the form a recorded receiver's entry decodes: the receiver itself, a field of it, or none.
func (r handlerRef) recordedFill() string {
	switch {
	case r.target == nil:
		return ""
	case r.target.field == r.field:
		return fillReceiver
	}
	return r.target.field // decodeTargetFor allows only the receiver's own form or one on a method of the receiver
}

// collectHandlerBindings lists the template's handlers, each once,
// sorted by event name.
func collectHandlerBindings(t liveTempl, pkg gosrc.Package, structs formstruct.Structs) ([]handlerBinding, error) {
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
		bindings, err := at.handlerBindings(t.Name, t.BennuName(), state, pkg, structs)
		if err != nil {
			return nil, err
		}
		for _, h := range bindings {
			table := h.event()
			if h.receiverRecorded {
				table = h.typ + " " + table // a recorded receiver's entry goes into its type's table
			}
			prev, ok := seen[table]
			if ok && prev.field != h.field {
				return nil, fmt.Errorf("%s.%s and %s.%s: two form fields of type %s give one event name, so call one field's method from a method of the state", state.Name, prev.field, state.Name, h.field, h.typ)
			}
			if ok && prev.fill != h.fill && prev.fill != "" && h.fill != "" {
				return nil, fmt.Errorf("%s is bound on two forms, %s and %s, so bind another method on one of them", h.event(), prev.fill, h.fill)
			}
			if ok && prev.fill != h.fill {
				return nil, fmt.Errorf("%s is bound on a form and on another element, so bind another method on the other element", h.event())
			}
			if ok {
				continue
			}
			seen[table] = h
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
//
//	func (t *Thermostat) SetTemperature(lv bennu.Ctx, degrees int)
//	                                                 ^^^^^^^^^^^
//	                                                 the value parameters, after lv
//	func (c *C) Tick()                                             none: no lv, no values
func valueParams(sig gosrc.Signature) []gosrc.Param {
	if templsrc.LeadsWithCtx(sig.Params) {
		return sig.Params[1:]
	}
	return sig.Params
}

// bindable reports whether the bennu CLI can bind a parameter of this type.
func bindable(typ gosrc.TypeRef) bool {
	return fillable(typ) && !typ.Pointer
}

// fillable reports whether Decode reads a form field of this type, pointer or not.
func fillable(typ gosrc.TypeRef) bool {
	if typ.Pointer {
		typ, _ = typ.Elem() // a pointer has an element
	}
	return read.Reads(typ.Kind())
}

// parses reports whether a phx-value literal can be converted from a string to
// the parameter's type.
func parses(value string, typ gosrc.TypeRef) bool {
	return read.Can(typ.Kind(), value)
}

// valueBindings pairs a handler's value parameters with the values in its scope.
//
//	<button phx-click={ livegen.On(lv, t.SetTemperature) } phx-value-degrees="68">68</button>
//	                                                              ^^^^^^^  ^^
//	                                                              key      the literal, which must parse as the parameter's type
//	func (t *Thermostat) SetTemperature(lv bennu.Ctx, degrees int)
//	                                                 ^^^^^^^^^^^
//	                                                 the parameter p, bound to values[p.Name]
func valueBindings(element string, values map[string]phxValue, method string, sig gosrc.Signature) ([]valueBinding, error) {
	var list []valueBinding
	for _, p := range valueParams(sig) {
		if !bindable(p.Type) {
			return nil, fmt.Errorf("%s: parameter %s has type %s, which bennu cannot bind", method, p.Name, p.Type.Text)
		}
		v, ok := values[p.Name]
		if !ok {
			return nil, fmt.Errorf("<%s>: %s wants phx-value-%s", element, method, p.Name)
		}
		if !v.dynamic {
			if !parses(v.literal, p.Type) {
				return nil, fmt.Errorf("<%s phx-value-%s=%q>: %s wants %s", element, p.Name, v.literal, method, p.Type.Text)
			}
		}
		list = append(list, newValueBinding(element, method, p, v))
	}
	return list, nil
}

// reportUnusedValues rejects the element's own values absent from used.
func (at sourceElement) reportUnusedValues(used map[string]bool) error {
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

// bindValues binds handlers to their scope's values and reports the outer keys in use.
func (at sourceElement) bindValues(state gosrc.Param, pkg gosrc.Package, structs formstruct.Structs, outer map[string]phxValue) ([]valueBinding, map[string]bool, error) {
	values := map[string]phxValue{}
	maps.Copy(values, outer)
	maps.Copy(values, at.values)
	used := map[string]bool{}
	var list []valueBinding
	for _, r := range at.refs {
		_, typ, err := r.receiverType(state, pkg, structs)
		if err != nil {
			return nil, nil, err
		}
		sig, found := typ.Method(r.method)
		if !found {
			for k := range values {
				used[k] = true
			}
			continue
		}
		bound, err := valueBindings(at.name, values, r.method, sig)
		if err != nil {
			return nil, nil, err
		}
		for _, b := range bound {
			used[b.param.Name] = true
		}
		list = append(list, bound...)
	}
	for _, c := range at.conds {
		for _, branch := range c {
			bound, taken, err := branch.bindValues(state, pkg, structs, values)
			if err != nil {
				return nil, nil, err
			}
			maps.Copy(used, taken)
			list = append(list, bound...)
		}
	}
	if err := at.reportUnusedValues(used); err != nil {
		return nil, nil, err
	}
	taken := map[string]bool{}
	for k := range used {
		if _, own := at.values[k]; !own {
			taken[k] = true
		}
	}
	return list, taken, nil
}

// collectValueBindings lists the template's value bindings, checked
// against the state type.
func collectValueBindings(t liveTempl, pkg gosrc.Package, structs formstruct.Structs) ([]valueBinding, error) {
	state, err := t.State()
	if err != nil {
		return nil, err
	}
	var list []valueBinding
	for _, at := range t.sources {
		bound, _, err := at.bindValues(state, pkg, structs, nil)
		if err != nil {
			return nil, err
		}
		list = append(list, bound...)
	}
	return list, nil
}

// receiverType returns the handler method's receiver base type name and the type's declarations.
func (r handlerRef) receiverType(state gosrc.Param, pkg gosrc.Package, structs formstruct.Structs) (string, gosrc.Type, error) {
	if !r.recorded && r.receiver != state.Name {
		return "", gosrc.Type{}, fmt.Errorf("phx-%s={ %s }: want a method of %s, the state parameter", r.event, r, state.Name)
	}
	selected := state.Type
	if r.recorded {
		ref, err := walkTypePath(state.Type, r.typePath, pkg)
		if err != nil {
			return "", gosrc.Type{}, fmt.Errorf("%s: %w", r, err)
		}
		selected = ref
	} else if r.field != "" {
		field, _, err := formTypeOf(state, pkg, structs, fieldPath(r.field))
		if err != nil {
			return "", gosrc.Type{}, fmt.Errorf("phx-%s={ %s }: %w", r.event, r, err)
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

// walkTypePath follows fields and [] steps to a receiver's package type.
func walkTypePath(root gosrc.TypeRef, path []string, pkg gosrc.Package) (gosrc.TypeRef, error) {
	cur := root
	for _, seg := range path {
		var ok bool
		if seg == "[]" {
			cur, ok = cur.Elem()
			if ok && !cur.Pointer {
				return gosrc.TypeRef{}, fmt.Errorf("%s holds copies of its elements, so range over pointers for a handler on the element", cur.Text)
			}
		} else {
			cur, ok = pkg.TypeAt(cur, seg)
		}
		if !ok {
			return gosrc.TypeRef{}, fmt.Errorf("the package does not declare the type at %s", strings.Join(path, "."))
		}
	}
	if _, found := pkg.Type(cur); !found {
		return gosrc.TypeRef{}, fmt.Errorf("want a receiver with a type of this package, not %s", cur.Text)
	}
	return cur, nil
}

// formTypeOf returns the form struct at a path of fields from the state.
func formTypeOf(state gosrc.Param, pkg gosrc.Package, structs formstruct.Structs, path []string) (gosrc.TypeRef, formstruct.Struct, error) {
	field, err := walkTypePath(state.Type, path, pkg)
	form, found := structs.Lookup(field)
	if err != nil || !found {
		return gosrc.TypeRef{}, formstruct.Struct{}, notAForm(state, pkg, path)
	}
	if field.Pointer && len(path) > 0 {
		return gosrc.TypeRef{}, formstruct.Struct{}, fmt.Errorf("%s holds a pointer to a form, so declare it as a value", path[len(path)-1])
	}
	return field, form, nil
}

// notAForm explains why the field at the path is not a form.
func notAForm(state gosrc.Param, pkg gosrc.Package, path []string) error {
	if len(path) > 0 {
		last := path[len(path)-1]
		if parent, err := walkTypePath(state.Type, path[:len(path)-1], pkg); err == nil {
			if field, ok := pkg.TypeAt(parent, last); ok && field.Name == "" {
				text := strings.TrimPrefix(field.Text, "*")
				switch {
				case strings.HasPrefix(text, "struct"):
					return fmt.Errorf("%s has an unnamed struct type, and a form needs a named, non-generic struct type of this package", last)
				case strings.Contains(text, "[") && !strings.HasPrefix(text, "["):
					return fmt.Errorf("%s has the generic type %s, and a form needs a named, non-generic struct type of this package", last, text)
				}
			}
		}
	}
	return fmt.Errorf("want a field of %s whose type embeds form.Form", state.Name)
}

// fieldPath splits a dotted field path, and returns none for the empty one.
func fieldPath(dotted string) []string {
	if dotted == "" {
		return nil
	}
	return strings.Split(dotted, ".")
}

// formSteps is the path from the state to the handler's form: a path of the state's fields, or one below a loop's element.
func (r handlerRef) formSteps(state gosrc.Param) ([]string, error) {
	fields := fieldPath(r.target.field)
	switch {
	case r.target.receiver == state.Name:
		return fields, nil
	case r.recorded:
		elem := r.typePath[:len(r.typePath)-len(fieldPath(r.field))]
		return append(slices.Clone(elem), fields...), nil
	}
	return nil, fmt.Errorf("want a field of %s, the state parameter", state.Name)
}

// checkFill checks that Decode can fill the handler's form and that the form's inputs match its tags.
func checkFill(state gosrc.Param, pkg gosrc.Package, structs formstruct.Structs, ref handlerRef, inputs []groupInput) error {
	target := ref.target
	if target == nil {
		return nil
	}
	steps, err := ref.formSteps(state)
	if err != nil {
		return fmt.Errorf("for={ %s.%s }: %w", target.receiver, target.field, err)
	}
	_, form, err := formTypeOf(state, pkg, structs, steps)
	if err != nil {
		return fmt.Errorf("for={ %s.%s }: %w", target.receiver, target.field, err)
	}
	if err := checkGroupInputs(inputs, form.Fields()); err != nil {
		return fmt.Errorf("for={ %s.%s }: %w", state.Name, target.field, err)
	}
	return nil
}

// checkGroupInputs rejects checkbox and radio names without matching form tags.
// For groups read into bools, it also rejects literal checkbox values without matching value: tags.
func checkGroupInputs(inputs []groupInput, fields forminfo.Fields) error {
	for _, in := range inputs {
		found := fields.ByInputName(in.name)
		switch {
		case len(found) == 0:
			return fmt.Errorf("<input type=%q name=%q>: no field has the tag form:%q", in.typ, in.name, in.name)
		case in.typ == "checkbox" && in.value != "" && !slices.ContainsFunc(found, func(f forminfo.Field) bool { return f.Value == "" || f.Value == in.value }):
			return fmt.Errorf("<input type=%q name=%q value=%q>: no field has the tag value:%q", in.typ, in.name, in.value, in.value)
		}
	}
	return nil
}
