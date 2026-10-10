// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"sort"
	"strings"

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
func (at sourceElement) handlerBindings(template string, state gosrc.Param, pkg gosrc.Package) ([]handlerBinding, error) {
	var list []handlerBinding
	for _, ref := range at.handlers() {
		base, typ, err := ref.receiverType(state, pkg)
		if err != nil {
			return nil, err
		}
		if err := checkFill(state, pkg, ref, at.inputs); err != nil {
			return nil, err
		}
		sig, found := typ.Method(ref.method)
		key, err := ref.entryKey(base)
		if err != nil {
			return nil, fmt.Errorf("bennu.On(lv, %s): %w", ref, err)
		}
		passLv := !found || templsrc.LeadsWithCtx(sig.Params)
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
		bindings, err := at.handlerBindings(t.Name, state, pkg)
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
				return nil, fmt.Errorf("%s.%s and %s.%s: two form fields of type %s give one event name, so write lv.WithID(%q) in one form's bennu.On calls", state.Name, prev.field, state.Name, h.field, h.typ, h.field)
			}
			if ok && prev.fill != h.fill && prev.fill != "" && h.fill != "" {
				return nil, fmt.Errorf("%s is bound on two forms, %s and %s, so write lv.WithID(%q) in one of them", h.event(), prev.fill, h.fill, h.fill)
			}
			if ok && prev.fill != h.fill {
				return nil, fmt.Errorf("%s is bound on a form and on another element, so write lv.WithID with the form's field in the form's bennu.On call", h.event())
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
	return read.Reads(typ.Name) && typ.Pkg == ""
}

// parses reports whether a phx-value literal can be converted from a string to
// the parameter's type.
func parses(value string, typ gosrc.TypeRef) error {
	return read.Check(typ.Name, value)
}

// valueBindings pairs a handler's value parameters with the values in its scope.
//
//	<button phx-click={ bennu.On(lv, t.SetTemperature) } phx-value-degrees="68">68</button>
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
			if err := parses(v.literal, p.Type); err != nil {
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
func (at sourceElement) bindValues(state gosrc.Param, pkg gosrc.Package, outer map[string]phxValue) ([]valueBinding, map[string]bool, error) {
	values := map[string]phxValue{}
	maps.Copy(values, outer)
	maps.Copy(values, at.values)
	used := map[string]bool{}
	var list []valueBinding
	for _, r := range at.refs {
		_, typ, err := r.receiverType(state, pkg)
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
			bound, taken, err := branch.bindValues(state, pkg, values)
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
func collectValueBindings(t liveTempl, pkg gosrc.Package) ([]valueBinding, error) {
	state, err := t.State()
	if err != nil {
		return nil, err
	}
	var list []valueBinding
	for _, at := range t.sources {
		bound, _, err := at.bindValues(state, pkg, nil)
		if err != nil {
			return nil, err
		}
		list = append(list, bound...)
	}
	return list, nil
}

// formPath is the import path of the form package.
const formPath = "github.com/bilus/bennu/form"

// receiverType returns the handler method's receiver base type name and the type's declarations.
func (r handlerRef) receiverType(state gosrc.Param, pkg gosrc.Package) (string, gosrc.Type, error) {
	if !r.recorded && r.receiver != state.Name {
		return "", gosrc.Type{}, fmt.Errorf("bennu.On(lv, %s): want a method of %s, the state parameter", r, state.Name)
	}
	selected := state.Type
	if r.recorded {
		ref, err := walkTypePath(state.Type, r.typePath, pkg)
		if err != nil {
			return "", gosrc.Type{}, fmt.Errorf("%s: %w", r, err)
		}
		selected = ref
	} else if r.field != "" {
		field, _, err := formTypeOf(state, pkg, fieldPath(r.field))
		if err != nil {
			return "", gosrc.Type{}, fmt.Errorf("bennu.On(lv, %s): %w, or write %s without bennu.On for a handler on another field", r, err, r)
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
			cur, ok = gosrc.ElemType(cur)
			if ok && !cur.Pointer {
				return gosrc.TypeRef{}, fmt.Errorf("%s holds copies of its elements, so range over pointers for a handler on the element", cur.Text)
			}
		} else {
			cur, ok = pkg.FieldType(cur, seg)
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

// formTypeOf returns the type at a path of fields from the state, which must embed form.Form, and its declarations.
func formTypeOf(state gosrc.Param, pkg gosrc.Package, path []string) (gosrc.TypeRef, gosrc.Type, error) {
	field, err := walkTypePath(state.Type, path, pkg)
	formType, found := pkg.Type(field)
	if err != nil || !found || !formType.Embeds(formPath, "Form") {
		return gosrc.TypeRef{}, gosrc.Type{}, notAForm(state, pkg, path)
	}
	if field.Pointer && len(path) > 0 {
		return gosrc.TypeRef{}, gosrc.Type{}, fmt.Errorf("%s holds a pointer to a form, so declare it as a value", path[len(path)-1])
	}
	return field, formType, nil
}

// notAForm explains why the field at the path is not a form.
func notAForm(state gosrc.Param, pkg gosrc.Package, path []string) error {
	if len(path) > 0 {
		last := path[len(path)-1]
		if parent, err := walkTypePath(state.Type, path[:len(path)-1], pkg); err == nil {
			if field, ok := pkg.FieldType(parent, last); ok && field.Name == "" {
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
func checkFill(state gosrc.Param, pkg gosrc.Package, ref handlerRef, inputs []groupInput) error {
	target := ref.target
	if target == nil {
		return nil
	}
	steps, err := ref.formSteps(state)
	if err != nil {
		return fmt.Errorf("bennu.For(lv, &%s.%s): %w", target.receiver, target.field, err)
	}
	_, formType, err := formTypeOf(state, pkg, steps)
	if err != nil {
		return fmt.Errorf("bennu.For(lv, &%s.%s): %w", target.receiver, target.field, err)
	}
	readsSlice := map[string]bool{} // each [] name, true when a slice reads it
	for _, f := range formType.Fields() {
		name := f.Tag("form")
		if name == "" {
			continue
		}
		if err := checkFormField(f, pkg); err != nil {
			return fmt.Errorf("%s.%s.%s %w", state.Name, target.field, f.Name, err)
		}
		if !strings.HasSuffix(name, "[]") {
			continue
		}
		slice := f.Tag("value") == ""
		if was, ok := readsSlice[name]; ok && was != slice {
			return fmt.Errorf("%s.%s reads %q both into a slice and into bools with value: tags", state.Name, target.field, name)
		}
		readsSlice[name] = slice
	}
	if err := checkGroupInputs(inputs, formType); err != nil {
		return fmt.Errorf("bennu.For(lv, &%s.%s): %w", state.Name, target.field, err)
	}
	return nil
}

// checkGroupInputs rejects checkbox and radio names without matching form tags.
// For groups read into bools, it also rejects literal checkbox values without matching value: tags.
func checkGroupInputs(inputs []groupInput, formType gosrc.Type) error {
	values := map[string][]string{} // each tagged name, with the value: tag of each of its fields
	for _, f := range formType.Fields() {
		if name := f.Tag("form"); name != "" {
			values[name] = append(values[name], f.Tag("value"))
		}
	}
	for _, in := range inputs {
		tags, ok := values[in.name]
		switch {
		case !ok:
			return fmt.Errorf("<input type=%q name=%q>: no field has the tag form:%q", in.typ, in.name, in.name)
		case in.typ == "checkbox" && in.value != "" && !slices.Contains(tags, "") && !slices.Contains(tags, in.value):
			return fmt.Errorf("<input type=%q name=%q value=%q>: no field has the tag value:%q", in.typ, in.name, in.value, in.value)
		}
	}
	return nil
}

// checkFormField returns nil for a tagged field Decode can fill, or an error explaining its rejection.
func checkFormField(f gosrc.Field, pkg gosrc.Package) error {
	name, value := f.Tag("form"), f.Tag("value")
	if !token.IsExported(f.Name) {
		return fmt.Errorf("is unexported, and Decode sets only exported fields")
	}
	shape, ok, err := shapeOf(f.Type.Text, f.Path(), pkg)
	switch {
	case err != nil:
		return fmt.Errorf("has type %s: %w", f.Type.Text, err)
	case !ok:
		return fmt.Errorf("has type %s, which bennu cannot fill", f.Type.Text)
	case value != "" && (shape != (fieldShape{basic: "bool"}) || !strings.HasSuffix(name, "[]")):
		return fmt.Errorf("has the tag value:%q, which needs a bool field and a name ending in []", value)
	case value != "":
		return nil
	case shape.slice && !strings.HasSuffix(name, "[]"):
		return fmt.Errorf("is a slice, so its input's name ends in [], not %q", name)
	case !shape.slice && strings.HasSuffix(name, "[]"):
		return fmt.Errorf("reads %q, whose values need a slice or bools with value: tags", name)
	}
	return nil
}

// fieldShape describes a basic type Decode can read, directly, through a pointer or in a slice.
type fieldShape struct {
	basic   string
	pointer bool
	slice   bool
}

// shapeOf resolves type declarations to a shape Decode can read, reporting false for unsupported shapes.
// The path identifies the package of a qualified name in text.
func shapeOf(text, path string, pkg gosrc.Package) (fieldShape, bool, error) {
	var s fieldShape
	for range 10 { // a cycle, such as type a b with type b a, stops after ten declarations
		if rest, ok := strings.CutPrefix(text, "[]"); ok {
			if s.slice || s.pointer {
				return fieldShape{}, false, nil
			}
			s.slice, text = true, rest
			continue
		}
		if rest, ok := strings.CutPrefix(text, "*"); ok {
			if s.slice || s.pointer {
				return fieldShape{}, false, nil
			}
			s.pointer, text = true, rest
			continue
		}
		ref, err := gosrc.ParseType(text)
		switch {
		case err != nil || ref.Name == "":
			return fieldShape{}, false, nil
		case ref.Pkg != "" && path == "":
			return fieldShape{}, false, fmt.Errorf("no import declares %s", ref.Pkg)
		case ref.Pkg != "":
			return importedShape(s, pkg.Path, path, ref.Name)
		case read.Reads(ref.Name):
			s.basic = ref.Name
			return s, !(s.slice && s.basic == "bool"), nil
		}
		t, ok := pkg.Type(ref)
		if !ok || t.Underlying() == "" {
			return fieldShape{}, false, nil
		}
		text, path = t.Underlying(), t.UnderlyingPath()
	}
	return fieldShape{}, false, nil
}

// importedShape completes a field shape using the underlying type from another package.
func importedShape(s fieldShape, dir, path, name string) (fieldShape, bool, error) {
	u, err := gosrc.ImportedUnderlying(dir, path, name)
	if err != nil {
		return fieldShape{}, false, err
	}
	for {
		switch t := u.(type) {
		case *types.Slice:
			if s.slice || s.pointer {
				return fieldShape{}, false, nil
			}
			s.slice, u = true, t.Elem().Underlying()
		case *types.Pointer:
			if s.slice || s.pointer {
				return fieldShape{}, false, nil
			}
			s.pointer, u = true, t.Elem().Underlying()
		case *types.Basic:
			s.basic = t.Name()
			return s, read.Reads(s.basic) && !(s.slice && s.basic == "bool"), nil
		default:
			return fieldShape{}, false, nil
		}
	}
}
