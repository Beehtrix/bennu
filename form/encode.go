// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"fmt"
	"maps"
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
	base := pl.baselineOf(rv)
	rv.Field(pl.form).Set(reflect.ValueOf(newForm(maps.Clone(base.values), map[string]string{}, nil, false, base)))
	return v
}

// Validate syncs the form, drops all but parse errors, then runs the rules.
func Validate(f Struct) error {
	rv, pl, err := formPlan(f)
	if err != nil {
		return err
	}
	fm := rv.Field(pl.form).Addr().Interface().(*Form)
	pl.sync(rv, fm)
	fm.dropAddedErrors() // a parse error stays
	if err := pl.checkTags(rv, fm); err != nil {
		return err
	}
	if rules, ok := f.(interface{ Validate() }); ok {
		rules.Validate()
	}
	fm.baseAdds = fm.adds // the new errors describe the synced fields
	return nil
}

// Update calls fn, then syncs the fields fn changed.
func Update(f Struct, fn func()) error {
	rv, pl, err := formPlan(f)
	if err != nil {
		return err
	}
	fm := rv.Field(pl.form).Addr().Interface().(*Form)
	pl.sync(rv, fm) // fn starts from a synced form
	fn()
	pl.sync(rv, fm)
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
func (pl plan) baselineOf(rv reflect.Value) baseline {
	values, lists, members := map[string]string{}, map[string][]string{}, map[int]bool{}
	for _, fp := range pl.fields {
		switch {
		case fp.list:
			lists[fp.name] = formatList(rv.Field(fp.index), fp.kind)
		case fp.value != "":
			members[fp.index] = rv.Field(fp.index).Bool()
		default:
			values[fp.name] = format(rv.Field(fp.index), fp.kind)
		}
	}
	return newBaseline(values, lists, members)
}

// sync rewrites each changed field's text, drops its older errors and resets the baseline.
func (pl plan) sync(rv reflect.Value, fm *Form) {
	if fm.base.values == nil {
		fm.base, fm.baseAdds = pl.baselineOf(rv), fm.adds // a zero form keeps its empty texts
		return
	}
	for _, fp := range pl.fields {
		switch {
		case fp.list:
			if slices.Equal(formatList(rv.Field(fp.index), fp.kind), fm.base.lists[fp.name]) {
				continue
			}
		case fp.value != "":
			if rv.Field(fp.index).Bool() == fm.base.members[fp.index] {
				continue
			}
		default:
			text := format(rv.Field(fp.index), fp.kind)
			if text == fm.base.values[fp.name] {
				continue
			}
			fm.setText(fp.name, text)
		}
		fm.dropErrorsBefore(fp.name, fm.baseAdds) // an error added since the baseline stays
	}
	fm.base, fm.baseAdds = pl.baselineOf(rv), fm.adds
}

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
