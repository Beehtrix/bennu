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
	sf, err := structFieldsOf(v.Elem().Type())
	if err != nil {
		return err
	}
	sf.decode(v.Elem(), src)
	return nil
}

// structFields is a form struct's tagged fields and the index of its embedded Form.
type structFields struct {
	form   int
	fields []field
}

func newStructFields(form int, fields []field) structFields {
	return structFields{form: form, fields: fields}
}

// field is a tagged field, with its index, input name and kind.
type field struct {
	index   int
	input   string
	kind    reflect.Kind // the element's kind, for a list
	pointer bool
	list    bool   // identifies a slice field read from a [] name
	value   string // value records the value: tag for a bool read from a [] name, or an empty string
	rules   string // the field's validate: tag
}

// newField records a tagged field's index, input name, kind and pointer or list shape.
func newField(index int, input string, kind reflect.Kind, pointer, list bool, value, rules string) field {
	return field{index: index, input: input, kind: kind, pointer: pointer, list: list, value: value, rules: rules}
}

var (
	fieldCache sync.Map
	formType   = reflect.TypeFor[Form]()
)

// structFieldsOf returns the type's tagged fields, read on the first call.
func structFieldsOf(t reflect.Type) (structFields, error) {
	if cached, ok := fieldCache.Load(t); ok {
		return cached.(structFields), nil
	}
	sf, err := readStructFields(t)
	if err != nil {
		return structFields{}, err
	}
	fieldCache.Store(t, sf)
	return sf, nil
}

// readStructFields reads the type's tagged fields, with an error for an unusable field.
func readStructFields(t reflect.Type) (structFields, error) {
	form := -1
	var fields []field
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
			return structFields{}, fmt.Errorf("form: %s.%s is unexported, and Decode sets only exported fields", t.Name(), f.Name)
		}
		if value := f.Tag.Get("value"); value != "" {
			if f.Type.Kind() != reflect.Bool || !isList(name) {
				return structFields{}, fmt.Errorf("form: %s.%s has the tag value:%q, which needs a bool field and a name ending in []", t.Name(), f.Name, value)
			}
			fields = append(fields, newField(i, name, reflect.Bool, false, false, value, f.Tag.Get("validate")))
			continue
		}
		ft, pointer, list := f.Type, false, f.Type.Kind() == reflect.Slice
		switch {
		case list && !isList(name):
			return structFields{}, fmt.Errorf("form: %s.%s is a slice, so its input's name ends in [], not %q", t.Name(), f.Name, name)
		case !list && isList(name):
			return structFields{}, fmt.Errorf("form: %s.%s reads %q, whose values need a slice or bools with value: tags", t.Name(), f.Name, name)
		case list:
			ft = ft.Elem()
		case ft.Kind() == reflect.Pointer:
			ft, pointer = ft.Elem(), true
		}
		switch k := ft.Kind(); {
		case k == reflect.String, k == reflect.Int, k == reflect.Int64, k == reflect.Float64, k == reflect.Bool && !list:
			fields = append(fields, newField(i, name, k, pointer, list, "", f.Tag.Get("validate")))
		default:
			return structFields{}, fmt.Errorf("form: %s.%s has type %s, which Decode cannot read", t.Name(), f.Name, f.Type)
		}
	}
	readsSlice := map[string]bool{} // each [] name, true when a slice reads it
	for _, fd := range fields {
		if !isList(fd.input) {
			continue
		}
		if slice, ok := readsSlice[fd.input]; ok && slice != fd.list {
			return structFields{}, fmt.Errorf("form: %s reads %q both into a slice and into bools with value: tags", t.Name(), fd.input)
		}
		readsSlice[fd.input] = fd.list
	}
	if form < 0 {
		return structFields{}, fmt.Errorf("form: %s does not embed form.Form", t.Name())
	}
	return newStructFields(form, fields), nil
}

// decode reads every tagged field and replaces the embedded Form.
// Inputs missing from the event count as unused, following Phoenix's used_input?.
func (sf structFields) decode(v reflect.Value, src source) {
	prev := v.Field(sf.form).Addr().Interface().(*Form)
	texts := map[string]string{}
	errs, unused := map[string]string{}, map[string]bool{}
	for _, fd := range sf.fields {
		_, marked := src.Value(unusedKey(fd.input))
		_, sent := src.List(fd.input)
		unused[fd.input] = marked || !sent // Phoenix counts an input missing from the event as unused
		fv := v.Field(fd.index)
		switch {
		case fd.list:
			values, sent := src.List(fd.input)
			if !sent {
				prev.carry(fd.input, texts, errs)
				continue
			}
			kept := nonEmpty(values)
			if unused[fd.input] && len(kept) == 0 {
				continue
			}
			if msg := setList(fv, fd.kind, kept); msg != "" {
				errs[fd.input] = msg
			}
		case fd.value != "":
			values, sent := src.List(fd.input)
			kept := nonEmpty(values)
			if !sent || unused[fd.input] && len(kept) == 0 {
				continue
			}
			fv.SetBool(slices.Contains(kept, fd.value))
		case fd.kind == reflect.Bool && !fd.pointer:
			text, sent := src.Value(fd.input)
			if !sent {
				prev.carry(fd.input, texts, errs)
				continue
			}
			texts[fd.input] = text
			fv.SetBool(text == "on" || text == "true")
		default:
			text, sent := src.Value(fd.input)
			if !sent {
				prev.carry(fd.input, texts, errs)
				continue
			}
			texts[fd.input] = text
			if text == "" && (unused[fd.input] || fd.required()) {
				continue
			}
			if msg := decodeText(fv, fd, text); msg != "" {
				errs[fd.input] = msg
			}
		}
	}
	v.Field(sf.form).Set(reflect.ValueOf(newForm(texts, errs, unused, true, sf.baselineOf(v))))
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
func decodeText(fv reflect.Value, fd field, text string) string {
	if fd.pointer && text == "" {
		fv.Set(reflect.Zero(fv.Type()))
		return ""
	}
	target := fv
	if fd.pointer {
		target = reflect.New(fv.Type().Elem()).Elem()
	}
	if msg := set(target, fd.kind, text); msg != "" {
		return msg
	}
	if fd.pointer {
		fv.Set(target.Addr())
	}
	return ""
}

// setList parses values into the slice field, returning an error message on failure.
func setList(fv reflect.Value, kind reflect.Kind, values []string) string {
	list := reflect.MakeSlice(fv.Type(), len(values), len(values))
	for i, text := range values {
		if msg := set(list.Index(i), kind, text); msg != "" {
			return msg
		}
	}
	fv.Set(list)
	return ""
}

// nonEmpty returns a copy of values with empty strings removed.
func nonEmpty(values []string) []string {
	return slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "" })
}

// set parses text into the field, or returns the message for the kind.
func set(fv reflect.Value, kind reflect.Kind, text string) string {
	switch kind {
	case reflect.String:
		fv.SetString(text)
	case reflect.Int, reflect.Int64:
		n, err := strconv.ParseInt(text, 10, fv.Type().Bits())
		if err != nil {
			return "must be a whole number"
		}
		fv.SetInt(n)
	case reflect.Float64:
		x, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return "must be a number"
		}
		fv.SetFloat(x)
	case reflect.Bool:
		fv.SetBool(text == "on" || text == "true")
	}
	return ""
}
