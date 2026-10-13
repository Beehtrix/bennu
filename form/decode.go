// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/read"
)

// Values supplies a form event's values by input name.
type Values interface {
	Value(name string) (string, bool)  // the last value, and whether the client sent the name
	List(name string) ([]string, bool) // every value, and whether the client sent the name
}

// Decode reads the form struct's tagged fields from the event's values.
func Decode(dst Struct, src Values) error {
	rv, sf, err := formStructFields(dst)
	if err != nil {
		return err
	}
	sf.decode(rv, src)
	return nil
}

// structFields is a form struct's model and the index of its embedded Form.
type structFields struct {
	form   int
	fields forminfo.Fields
}

func newStructFields(form int, fields forminfo.Fields) structFields {
	return structFields{form: form, fields: fields}
}

// fieldCase is the decoder's case for a tagged field.
type fieldCase int

const (
	scalar    fieldCase = iota // a text parsed as the basic kind, directly or behind a pointer
	checkbox                   // a bool, directly or behind a pointer: true for "on" or "true"
	list                       // a slice filled from every value of a list input
	groupBool                  // a bool with a value: tag, true when the list input sent its value
)

// caseOf classifies the field from three facts of the model, in this order.
func caseOf(fd forminfo.Field) fieldCase {
	switch {
	case fd.Value != "":
		return groupBool // Check guarantees a bool read from a list input
	case fd.IsList():
		return list // Check guarantees a slice
	case fd.Type.Basic() == reflect.Bool:
		return checkbox
	}
	return scalar
}

var (
	fieldCache sync.Map
	formType   = reflect.TypeFor[Form]()
)

// structFieldsOf returns the type's model, read on the first call.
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

// readStructFields reads the type's model through forminfo and runs the rules.
func readStructFields(t reflect.Type) (structFields, error) {
	fields, err := forminfo.FromReflect(t)
	if err != nil {
		return structFields{}, err
	}
	if err := fields.Check("form: " + t.Name()); err != nil {
		return structFields{}, err
	}
	form, ok := embeddedForm(t)
	if !ok {
		return structFields{}, fmt.Errorf("form: %s does not embed form.Form", t.Name())
	}
	return newStructFields(form, fields), nil
}

// embeddedForm returns the index of the struct's embedded Form, and whether it has one.
func embeddedForm(t reflect.Type) (int, bool) {
	for i := range t.NumField() {
		if f := t.Field(i); f.Anonymous && f.Type == formType {
			return i, true
		}
	}
	return -1, false
}

// decode reads every tagged field and replaces the embedded Form.
// Inputs missing from the event count as unused, following Phoenix's used_input?.
func (sf structFields) decode(v reflect.Value, src Values) {
	prev := v.Field(sf.form).Addr().Interface().(*Form)
	texts := map[string]string{}
	parseErrs, used := map[string]string{}, map[string]bool{}
	for _, fd := range sf.fields {
		name := fd.InputName
		_, marked := src.Value(unusedKey(name))
		_, sent := src.List(name)
		used[name] = sent && !marked // Phoenix counts an input missing from the event as unused
		fv := v.Field(fd.Index)
		switch caseOf(fd) {
		case list:
			values, sent := src.List(name)
			if !sent {
				prev.copyMissing(name, texts, parseErrs)
				continue
			}
			kept := nonEmpty(values)
			if !used[name] && len(kept) == 0 {
				continue
			}
			if msg := setList(fv, fd, kept); msg != "" {
				parseErrs[name] = msg
			}
		case groupBool:
			values, sent := src.List(name)
			kept := nonEmpty(values)
			if !sent || !used[name] && len(kept) == 0 {
				continue
			}
			fv.SetBool(slices.Contains(kept, fd.Value))
		case checkbox:
			text, sent := src.Value(name)
			if !sent {
				prev.copyMissing(name, texts, parseErrs)
				continue
			}
			texts[name] = text
			setBool(fv, text)
		case scalar:
			text, sent := src.Value(name)
			if !sent {
				prev.copyMissing(name, texts, parseErrs)
				continue
			}
			texts[name] = text
			if text == "" && (!used[name] || required(fd)) {
				continue
			}
			if msg := decodeText(fv, fd, text); msg != "" {
				parseErrs[name] = msg
			}
		}
	}
	v.Field(sf.form).Set(reflect.ValueOf(newForm(texts, parseErrs, used, sf.baselineOf(v))))
}

// copyMissing copies a missing input's nonempty text and parse error from this form.
func (f *Form) copyMissing(name string, texts, parseErrs map[string]string) {
	if text := f.texts[name]; text != "" {
		texts[name] = text // without an empty text, Blank reads the input as not sent
	}
	if msg, ok := f.parseErrs[name]; ok {
		parseErrs[name] = msg
	}
}

// setBool sets a checkbox field from its text, nil for a pointer sent empty.
func setBool(fv reflect.Value, text string) {
	if fv.Kind() == reflect.Pointer {
		if text == "" {
			fv.Set(reflect.Zero(fv.Type()))
			return
		}
		fv.Set(reflect.New(fv.Type().Elem()))
		fv = fv.Elem()
	}
	fv.SetBool(text == "on" || text == "true")
}

// decodeText parses a scalar field's text, or returns the parse message.
func decodeText(fv reflect.Value, fd forminfo.Field, text string) string {
	if fv.Kind() != reflect.Pointer {
		return parse(fv, fd, text)
	}
	if text == "" {
		fv.Set(reflect.Zero(fv.Type())) // an optional input sent empty
		return ""
	}
	target := reflect.New(fv.Type().Elem())
	if msg := parse(target.Elem(), fd, text); msg != "" {
		return msg
	}
	fv.Set(target)
	return ""
}

// setList parses the values into the slice field, or returns the first parse message.
func setList(fv reflect.Value, fd forminfo.Field, values []string) string {
	elems := reflect.MakeSlice(fv.Type(), len(values), len(values))
	for i, text := range values {
		if msg := parse(elems.Index(i), fd, text); msg != "" {
			return msg
		}
	}
	fv.Set(elems)
	return ""
}

// nonEmpty returns a copy of values with empty strings removed.
func nonEmpty(values []string) []string {
	return slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "" })
}

// parse reads the text into the value through read, or returns the parse message.
func parse(fv reflect.Value, fd forminfo.Field, text string) string {
	if err := read.Set(fv, text); err != nil {
		return parseMessage(fd.Type.Basic())
	}
	return ""
}

// parseMessage returns the parse error for the kind.
func parseMessage(k reflect.Kind) string {
	switch k {
	case reflect.Int, reflect.Int64:
		return "must be a whole number"
	case reflect.Float64:
		return "must be a number"
	}
	return "is invalid"
}
