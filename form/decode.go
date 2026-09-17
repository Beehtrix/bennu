// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"reflect"
	"strconv"
	"sync"
)

// source is an event's values by input name.
type source interface {
	Value(name string) (string, bool)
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
	kind    reflect.Kind
	pointer bool
}

func newFieldPlan(index int, name string, kind reflect.Kind, pointer bool) fieldPlan {
	return fieldPlan{index: index, name: name, kind: kind, pointer: pointer}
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

// readPlan reads the type's tags and rejects a field Decode cannot read.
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
		ft, pointer := f.Type, false
		if ft.Kind() == reflect.Pointer {
			ft, pointer = ft.Elem(), true
		}
		switch ft.Kind() {
		case reflect.String, reflect.Int, reflect.Int64, reflect.Float64, reflect.Bool:
			fields = append(fields, newFieldPlan(i, name, ft.Kind(), pointer))
		default:
			return plan{}, fmt.Errorf("form: %s.%s has type %s, which Decode cannot read", t.Name(), f.Name, f.Type)
		}
	}
	if form < 0 {
		return plan{}, fmt.Errorf("form: %s does not embed form.Form", t.Name())
	}
	return newPlan(form, fields), nil
}

// decode reads every planned field and sets the embedded Form.
func (pl plan) decode(v reflect.Value, src source) {
	texts, errs, unused := map[string]string{}, map[string]string{}, map[string]bool{}
	for _, fp := range pl.fields {
		text, sent := src.Value(fp.name)
		if sent {
			texts[fp.name] = text
		}
		_, unused[fp.name] = src.Value(UnusedKey(fp.name))
		field := v.Field(fp.index)
		if fp.kind == reflect.Bool && !fp.pointer {
			field.SetBool(sent && (text == "on" || text == "true"))
			continue
		}
		if !sent || (unused[fp.name] && text == "") {
			continue
		}
		if fp.pointer && text == "" {
			field.Set(reflect.Zero(field.Type()))
			continue
		}
		target := field
		if fp.pointer {
			target = reflect.New(field.Type().Elem()).Elem()
		}
		if msg := set(target, fp.kind, text); msg != "" {
			errs[fp.name] = msg
			continue
		}
		if fp.pointer {
			field.Set(target.Addr())
		}
	}
	v.Field(pl.form).Set(reflect.ValueOf(Filled(texts, errs, unused)))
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
