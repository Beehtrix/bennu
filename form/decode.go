// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"sync"
)

// source provides an event's submitted values by input name.
type source interface {
	Value(name string) (string, bool)  // returns the last value and whether the name was sent
	List(name string) ([]string, bool) // returns every value and whether the name was sent
}

// Decode reads the form struct's tagged fields from the event's values.
func Decode(dst any, src source) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("form: Decode wants a pointer to a struct, not %T", dst)
	}
	pl, err := planFor(v.Elem().Type())
	if err != nil {
		return err
	}
	pl.decode(v.Elem(), src)
	return nil
}

// plan is a form struct's tagged fields and the index of its embedded Form.
type plan struct {
	form   int
	fields []fieldPlan
}

func newPlan(form int, fields []fieldPlan) plan { return plan{form: form, fields: fields} }

// fieldPlan is one tagged field, with its index, input name and kind.
type fieldPlan struct {
	index   int
	name    string
	kind    reflect.Kind // the element's kind, for a list
	pointer bool
	list    bool   // identifies a slice field read from a [] name
	value   string // value records the value: tag for a bool read from a [] name, or an empty string
	rules   string // the field's validate: tag
}

// newFieldPlan records a tagged field's index, input name, kind and pointer or list shape.
func newFieldPlan(index int, name string, kind reflect.Kind, pointer, list bool, value, rules string) fieldPlan {
	return fieldPlan{index: index, name: name, kind: kind, pointer: pointer, list: list, value: value, rules: rules}
}

var (
	plans    sync.Map
	formType = reflect.TypeFor[Form]()
)

// planFor is the type's plan, computed on the first call.
func planFor(t reflect.Type) (plan, error) {
	if cached, ok := plans.Load(t); ok {
		return cached.(plan), nil
	}
	pl, err := readPlan(t)
	if err != nil {
		return plan{}, err
	}
	plans.Store(t, pl)
	return pl, nil
}

// readPlan builds a plan from the type's tags, rejecting fields Decode cannot fill.
func readPlan(t reflect.Type) (plan, error) {
	form := -1
	var fields []fieldPlan
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous && f.Type == formType {
			form = i
			continue
		}
		name := f.Tag.Get("form")
		if name == "" {
			continue
		}
		if !f.IsExported() {
			return plan{}, fmt.Errorf("form: %s.%s is unexported, and Decode sets only exported fields", t.Name(), f.Name)
		}
		if value := f.Tag.Get("value"); value != "" {
			if f.Type.Kind() != reflect.Bool || !isList(name) {
				return plan{}, fmt.Errorf("form: %s.%s has the tag value:%q, which needs a bool field and a name ending in []", t.Name(), f.Name, value)
			}
			fields = append(fields, newFieldPlan(i, name, reflect.Bool, false, false, value, f.Tag.Get("validate")))
			continue
		}
		ft, pointer, list := f.Type, false, f.Type.Kind() == reflect.Slice
		switch {
		case list && !isList(name):
			return plan{}, fmt.Errorf("form: %s.%s is a slice, so its input's name ends in [], not %q", t.Name(), f.Name, name)
		case !list && isList(name):
			return plan{}, fmt.Errorf("form: %s.%s reads %q, whose values need a slice or bools with value: tags", t.Name(), f.Name, name)
		case list:
			ft = ft.Elem()
		case ft.Kind() == reflect.Pointer:
			ft, pointer = ft.Elem(), true
		}
		switch k := ft.Kind(); {
		case k == reflect.String, k == reflect.Int, k == reflect.Int64, k == reflect.Float64, k == reflect.Bool && !list:
			fields = append(fields, newFieldPlan(i, name, k, pointer, list, "", f.Tag.Get("validate")))
		default:
			return plan{}, fmt.Errorf("form: %s.%s has type %s, which Decode cannot read", t.Name(), f.Name, f.Type)
		}
	}
	readsSlice := map[string]bool{} // each [] name, true when a slice reads it
	for _, fp := range fields {
		if !isList(fp.name) {
			continue
		}
		if slice, ok := readsSlice[fp.name]; ok && slice != fp.list {
			return plan{}, fmt.Errorf("form: %s reads %q both into a slice and into bools with value: tags", t.Name(), fp.name)
		}
		readsSlice[fp.name] = fp.list
	}
	if form < 0 {
		return plan{}, fmt.Errorf("form: %s does not embed form.Form", t.Name())
	}
	return newPlan(form, fields), nil
}

// decode reads every planned field and replaces the embedded Form.
// Inputs missing from the event count as unused, following Phoenix's used_input?.
func (pl plan) decode(v reflect.Value, src source) {
	prev := v.Field(pl.form).Addr().Interface().(*Form)
	texts := map[string]string{}
	errs, unused := map[string]string{}, map[string]bool{}
	for _, fp := range pl.fields {
		_, marked := src.Value(unusedKey(fp.name))
		_, sent := src.List(fp.name)
		unused[fp.name] = marked || !sent // Phoenix counts an input missing from the event as unused
		field := v.Field(fp.index)
		switch {
		case fp.list:
			values, sent := src.List(fp.name)
			if !sent {
				prev.carry(fp.name, texts, errs)
				continue
			}
			kept := nonEmpty(values)
			if unused[fp.name] && len(kept) == 0 {
				continue
			}
			if msg := setList(field, fp.kind, kept); msg != "" {
				errs[fp.name] = msg
			}
		case fp.value != "":
			values, sent := src.List(fp.name)
			kept := nonEmpty(values)
			if !sent || unused[fp.name] && len(kept) == 0 {
				continue
			}
			field.SetBool(slices.Contains(kept, fp.value))
		case fp.kind == reflect.Bool && !fp.pointer:
			text, sent := src.Value(fp.name)
			if !sent {
				prev.carry(fp.name, texts, errs)
				continue
			}
			texts[fp.name] = text
			field.SetBool(text == "on" || text == "true")
		default:
			text, sent := src.Value(fp.name)
			if !sent {
				prev.carry(fp.name, texts, errs)
				continue
			}
			texts[fp.name] = text
			if text == "" && (unused[fp.name] || fp.required()) {
				continue
			}
			if msg := decodeText(field, fp, text); msg != "" {
				errs[fp.name] = msg
			}
		}
	}
	v.Field(pl.form).Set(reflect.ValueOf(newForm(texts, errs, unused, true, pl.baselineOf(v))))
}

// carry preserves a missing input's nonempty text and parse error from the previous form.
// It omits empty text so Blank does not count the missing input as sent empty.
func (f *Form) carry(name string, texts, errs map[string]string) {
	if text := f.texts[name]; text != "" {
		texts[name] = text // without an empty text, Blank reads the input as not sent
	}
	if f.malformed[name] {
		errs[name] = f.Error(name) // the parse error comes first
	}
}

// decodeText parses a scalar or a pointer field's text, or returns the message.
func decodeText(field reflect.Value, fp fieldPlan, text string) string {
	if fp.pointer && text == "" {
		field.Set(reflect.Zero(field.Type()))
		return ""
	}
	target := field
	if fp.pointer {
		target = reflect.New(field.Type().Elem()).Elem()
	}
	if msg := set(target, fp.kind, text); msg != "" {
		return msg
	}
	if fp.pointer {
		field.Set(target.Addr())
	}
	return ""
}

// setList parses values into the slice field, returning an error message on failure.
func setList(field reflect.Value, kind reflect.Kind, values []string) string {
	list := reflect.MakeSlice(field.Type(), len(values), len(values))
	for i, text := range values {
		if msg := set(list.Index(i), kind, text); msg != "" {
			return msg
		}
	}
	field.Set(list)
	return ""
}

// nonEmpty returns a copy of values with empty strings removed.
func nonEmpty(values []string) []string {
	return slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "" })
}

// set parses text into the field, or returns the message for the kind.
func set(field reflect.Value, kind reflect.Kind, text string) string {
	switch kind {
	case reflect.String:
		field.SetString(text)
	case reflect.Int, reflect.Int64:
		n, err := strconv.ParseInt(text, 10, field.Type().Bits())
		if err != nil {
			return "must be a whole number"
		}
		field.SetInt(n)
	case reflect.Float64:
		x, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return "must be a number"
		}
		field.SetFloat(x)
	case reflect.Bool:
		field.SetBool(text == "on" || text == "true")
	}
	return ""
}
