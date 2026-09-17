// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"reflect"
	"strconv"
)

// New is the value with its texts filled from its tagged fields.
func New[T Struct](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	pl, err := planFor(rv.Type())
	if err != nil {
		return v
	}
	texts := map[string]string{}
	for _, fp := range pl.fields {
		texts[fp.name] = format(rv.Field(fp.index), fp.kind)
	}
	rv.Field(pl.form).Set(reflect.ValueOf(Form{texts: texts, errs: map[string]string{}}))
	return v
}

// Validate runs the struct's own rules, when it declares any.
func Validate[T Struct](f *T) error {
	if rules, ok := any(f).(interface{ Validate() }); ok {
		rules.Validate()
	}
	return nil
}

// Update runs fn, then writes the texts of the fields it changed.
func Update[T Struct](f *T, fn func()) error {
	before, err := snapshot(f)
	if err != nil {
		return err
	}
	fn()
	return encode(f, before)
}

// snap is a form's values and validation errors before a handler.
type snap struct {
	values map[string]string
	errs   map[string]string
	texts  uintptr
}

// snapshot reads the form's values and its validation errors.
func snapshot(f any) (snap, error) {
	rv, pl, err := formPlan(f)
	if err != nil {
		return snap{}, err
	}
	fm := rv.Field(pl.form).Interface().(Form)
	s := snap{values: map[string]string{}, errs: map[string]string{}, texts: mapID(fm.texts)}
	for _, fp := range pl.fields {
		s.values[fp.name] = format(rv.Field(fp.index), fp.kind)
		if msg := fm.errs[fp.name]; msg != "" {
			s.errs[fp.name] = msg
		}
	}
	return s, nil
}

// encode writes the texts of changed fields and drops their old errors.
func encode(f any, before snap) error {
	rv, pl, err := formPlan(f)
	if err != nil {
		return err
	}
	fm := rv.Field(pl.form).Addr().Interface().(*Form)
	if mapID(fm.texts) != before.texts {
		return nil // the handler replaced the whole form, so its texts stand
	}
	for _, fp := range pl.fields {
		text := format(rv.Field(fp.index), fp.kind)
		if text == before.values[fp.name] {
			continue
		}
		fm.setText(fp.name, text)
		if _, had := before.errs[fp.name]; had {
			fm.clearError(fp.name)
		}
	}
	return nil
}

// mapID tells one texts map from another, and nil from both.
func mapID(m map[string]string) uintptr { return reflect.ValueOf(m).Pointer() }

// formPlan is the struct behind the pointer, with its plan.
func formPlan(f any) (reflect.Value, plan, error) {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, plan{}, fmt.Errorf("form: want a pointer to a struct, not %T", f)
	}
	pl, err := planFor(v.Elem().Type())
	if err != nil {
		return reflect.Value{}, plan{}, err
	}
	return v.Elem(), pl, nil
}

// format is the field's value as an input's text.
func format(v reflect.Value, kind reflect.Kind) string {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	switch kind {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	}
	return ""
}
