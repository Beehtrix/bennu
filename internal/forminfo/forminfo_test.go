// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/forminfo"
	"github.com/bilus/bennu/internal/testcases"
)

// TestCheckField checks each test case's field alone against the rules.
func TestCheckField(t *testing.T) {
	type fieldCase struct {
		Name    string
		Field   string
		Type    string
		Input   string
		Value   string
		Rejects string
	}
	for _, c := range testcases.Read[fieldCase](t, "testdata/testcases/check-field.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			tags := forminfo.ParseTags(reflect.StructTag(fmt.Sprintf("form:%q value:%q", c.Input, c.Value)))
			f := forminfo.NewField(0, c.Field, typeOf(t, c.Type), tags)
			err := forminfo.Fields{f}.Check("profile")
			switch {
			case c.Rejects == "" && err != nil:
				t.Fatalf("Check rejected the field: %v", err)
			case c.Rejects != "" && (err == nil || !strings.Contains(err.Error(), c.Rejects)):
				t.Fatalf("Check answered %v, want a rejection naming %q", err, c.Rejects)
			}
		})
	}
}

// typeOf returns the field type of a sample value of the written type.
func typeOf(t *testing.T, typ string) forminfo.FieldType {
	t.Helper()
	samples := map[string]any{
		"string": "", "*int": new(int), "[]string": []string{}, "bool": false,
		"map[string]int": map[string]int{}, "uint": uint(0), "[]bool": []bool{}, "[]*string": []*string{},
	}
	sample, ok := samples[typ]
	if !ok {
		t.Fatalf("no sample value of type %s", typ)
	}
	rt := reflect.TypeOf(sample)
	elem := reflect.Invalid
	if k := rt.Kind(); k == reflect.Pointer || k == reflect.Slice {
		elem = rt.Elem().Kind()
	}
	return forminfo.NewFieldType(typ, rt.Kind(), elem)
}

// TestCheckRejectsANameReadTwoWays checks a [] name read into a slice and into bools.
func TestCheckRejectsANameReadTwoWays(t *testing.T) {
	fields := forminfo.Fields{
		forminfo.NewField(0, "Colors", typeOf(t, "[]string"), forminfo.ParseTags(`form:"finish[]"`)),
		forminfo.NewField(1, "Gloss", typeOf(t, "bool"), forminfo.ParseTags(`form:"finish[]" value:"gloss"`)),
	}
	if err := fields.Check("profile"); err == nil || !strings.Contains(err.Error(), "both into a slice and into bools") {
		t.Fatalf("Check answered %v, want a rejection of finish[]", err)
	}
}

// TestFromReflect describes a struct's tagged fields alone, each with its position.
func TestFromReflect(t *testing.T) {
	type profile struct {
		Note   string
		Name   string   `form:"name" validate:"required"`
		Age    *int     `form:"age"`
		Colors []string `form:"colors[]"`
	}
	fields, err := forminfo.FromReflect(reflect.TypeFor[profile]())
	if err != nil {
		t.Fatal(err)
	}
	want := forminfo.Fields{
		forminfo.NewField(1, "Name", forminfo.NewFieldType("string", reflect.String, reflect.Invalid), forminfo.ParseTags(`form:"name" validate:"required"`)),
		forminfo.NewField(2, "Age", forminfo.NewFieldType("*int", reflect.Pointer, reflect.Int), forminfo.ParseTags(`form:"age"`)),
		forminfo.NewField(3, "Colors", forminfo.NewFieldType("[]string", reflect.Slice, reflect.String), forminfo.ParseTags(`form:"colors[]"`)),
	}
	if !slices.Equal(fields, want) {
		t.Fatalf("FromReflect gave %v, want %v", fields, want)
	}
	if _, err := forminfo.FromReflect(reflect.TypeFor[int]()); err == nil {
		t.Fatal("an int was described as a struct")
	}
}
