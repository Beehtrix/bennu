// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
)

// New initializes form texts from v's tagged scalar fields and returns v.
// P only makes the compiler check that T embeds Form.
func New[T any, P interface {
	*T
	Struct
}](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	pl, err := planFor(rv.Type())
	if err != nil {
		return v
	}
	texts := map[string]string{}
	for _, fp := range pl.fields {
		if !isList(fp.name) {
			texts[fp.name] = format(rv.Field(fp.index), fp.kind)
		}
	}
	rv.Field(pl.form).Set(reflect.ValueOf(newForm(texts, map[string]string{}, nil, false)))
	return v
}

// Validate runs the tag rules of the used fields, then the struct's own rules when it declares any.
func Validate(f Struct) error {
	rv, pl, err := formPlan(f)
	if err != nil {
		return err
	}
	if err := pl.checkTags(rv, rv.Field(pl.form).Addr().Interface().(*Form)); err != nil {
		return err
	}
	if rules, ok := f.(interface{ Validate() }); ok {
		rules.Validate()
	}
	return nil
}

// Update calls fn and then updates the texts of scalar fields changed by fn.
func Update(f Struct, fn func()) error {
	before, err := snapshot(f)
	if err != nil {
		return err
	}
	fn()
	return encode(f, before)
}

// snap stores a form's scalar values, lists and validation errors before a handler call.
type snap struct {
	values  map[string]string
	lists   map[string][]string
	members map[int]bool // members records each bool with a value: tag by its field index
	errs    map[string]string
	adds    int // the form's count of AddError calls before the handler
	texts   uintptr
}

// snapshot captures the form's scalar values, lists and validation errors.
func snapshot(f any) (snap, error) {
	rv, pl, err := formPlan(f)
	if err != nil {
		return snap{}, err
	}
	fm := rv.Field(pl.form).Addr().Interface().(*Form)
	s := snap{values: map[string]string{}, lists: map[string][]string{}, members: map[int]bool{}, errs: map[string]string{}, adds: fm.adds, texts: mapID(fm.texts)}
	for _, fp := range pl.fields {
		switch {
		case fp.list:
			s.lists[fp.name] = formatList(rv.Field(fp.index), fp.kind)
		case fp.value != "":
			s.members[fp.index] = rv.Field(fp.index).Bool()
		default:
			s.values[fp.name] = format(rv.Field(fp.index), fp.kind)
		}
		if msg := fm.errs[fp.name]; msg != "" {
			s.errs[fp.name] = msg
		}
	}
	return s, nil
}

// encode updates the texts of changed scalar fields and clears old errors
// for all changed fields.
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
		switch {
		case fp.list:
			if slices.Equal(formatList(rv.Field(fp.index), fp.kind), before.lists[fp.name]) {
				continue
			}
		case fp.value != "":
			if rv.Field(fp.index).Bool() == before.members[fp.index] {
				continue
			}
		default:
			text := format(rv.Field(fp.index), fp.kind)
			if text == before.values[fp.name] {
				continue
			}
			fm.setText(fp.name, text)
		}
		if _, had := before.errs[fp.name]; had && fm.stamps[fp.name] <= before.adds {
			fm.clearError(fp.name) // an error the handler added during the call stays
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

// formatList formats each element of a list field as input text.
func formatList(v reflect.Value, kind reflect.Kind) []string {
	values := make([]string, v.Len())
	for i := range v.Len() {
		values[i] = format(v.Index(i), kind)
	}
	return values
}
