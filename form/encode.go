// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/bilus/bennu/internal/read"
)

// New initializes form texts from v's tagged scalar fields and returns v.
// It panics on an unsupported field type.
// P only makes the compiler check that T embeds Form.
func New[T any, P interface {
	*T
	Struct
}](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	sf, err := structFieldsOf(rv.Type())
	if err != nil {
		panic(fmt.Sprintf("internal error: %v", err))
	}
	base := sf.baselineOf(rv)
	rv.Field(sf.form).Set(reflect.ValueOf(newForm(maps.Clone(base.values), map[string]string{}, nil, base)))
	return v
}

// Validate syncs the form, drops all but parse errors, then runs the rules.
func Validate(f Struct) error {
	rv, sf, err := formStructFields(f)
	if err != nil {
		return err
	}
	fm := rv.Field(sf.form).Addr().Interface().(*Form)
	sf.sync(rv, fm)
	clear(fm.errs) // the parse errors stay
	if err := sf.checkTags(rv, fm); err != nil {
		return err
	}
	if rules, ok := f.(interface{ Validate() }); ok {
		rules.Validate()
	}
	fm.epoch++ // the new errors describe the synced fields
	return nil
}

// Update calls fn, then syncs the fields fn changed.
func Update(f Struct, fn func()) error {
	rv, sf, err := formStructFields(f)
	if err != nil {
		return err
	}
	fm := rv.Field(sf.form).Addr().Interface().(*Form)
	sf.sync(rv, fm) // fn starts from a synced form
	fn()
	sf.sync(rv, fm)
	return nil
}

// baseline is the formatted field values behind a form's texts.
type baseline struct {
	values  map[string]string   // each scalar field, nil in a zero form
	lists   map[string][]string // each list field
	members map[int]bool        // each bool with a value: tag, by field index
}

func newBaseline(values map[string]string, lists map[string][]string, members map[int]bool) baseline {
	return baseline{values: values, lists: lists, members: members}
}

// baselineOf formats every tagged field of the struct.
func (sf structFields) baselineOf(rv reflect.Value) baseline {
	values, lists, members := map[string]string{}, map[string][]string{}, map[int]bool{}
	for _, fd := range sf.fields {
		fv := rv.Field(fd.Index)
		switch caseOf(fd) {
		case list:
			lists[fd.InputName] = formatList(fv)
		case groupBool:
			members[fd.Index] = fv.Bool()
		case scalar, checkbox:
			values[fd.InputName] = format(fv)
		}
	}
	return newBaseline(values, lists, members)
}

// sync rewrites each changed field's text, drops its older errors and updates the baseline.
func (sf structFields) sync(rv reflect.Value, fm *Form) {
	if fm.base.values == nil {
		fm.base = sf.baselineOf(rv) // a zero form keeps its empty texts
		fm.epoch++
		return
	}
	for _, fd := range sf.fields {
		fv, name := rv.Field(fd.Index), fd.InputName
		switch caseOf(fd) {
		case list:
			texts := formatList(fv)
			if slices.Equal(texts, fm.base.lists[name]) {
				continue
			}
			fm.base.lists[name] = texts
		case groupBool:
			on := fv.Bool()
			if on == fm.base.members[fd.Index] {
				continue
			}
			fm.base.members[fd.Index] = on
		case scalar, checkbox:
			text := format(fv)
			if text == fm.base.values[name] {
				continue
			}
			fm.base.values[name] = text
			fm.setText(name, text)
		}
		fm.dropStale(name) // an error of this epoch stays
	}
	fm.epoch++
}

// Sync writes the texts of the changed fields and drops their stale errors.
func Sync(f Struct) error {
	rv, sf, err := formStructFields(f)
	if err != nil {
		return err
	}
	sf.sync(rv, rv.Field(sf.form).Addr().Interface().(*Form))
	return nil
}

// formStructFields returns the struct behind the pointer, with its model.
func formStructFields(f Struct) (reflect.Value, structFields, error) {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, structFields{}, fmt.Errorf("form: want a pointer to a struct, not %T", f)
	}
	sf, err := structFieldsOf(v.Elem().Type())
	if err != nil {
		return reflect.Value{}, structFields{}, err
	}
	return v.Elem(), sf, nil
}

// format returns the field's value as an input's text, empty for a nil pointer.
func format(v reflect.Value) string {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	text, err := read.Format(v)
	if err != nil {
		return "" // a kind outside read's set, which Check rejects first
	}
	return text
}

// formatList formats each element of a list field as input text.
func formatList(v reflect.Value) []string {
	values := make([]string, v.Len())
	for i := range v.Len() {
		values[i] = format(v.Index(i))
	}
	return values
}
