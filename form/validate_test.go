// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/testcases"
)

// matrix is a form with a field for each kind of input and rule.
type matrix struct {
	form.Form
	Name   string   `form:"name" validate:"required"`
	Nick   string   `form:"nick" validate:"min=3,max=8"`
	Email  string   `form:"email" validate:"email"`
	Age    int      `form:"age" validate:"required,gte=18"`
	Count  int      `form:"count"`
	Big    int64    `form:"big" validate:"required,lt=100"`
	Score  float64  `form:"score" validate:"gte=0,lte=10"`
	Bio    *string  `form:"bio" validate:"required"`
	Rank   *int     `form:"rank" validate:"gte=1"`
	Agree  bool     `form:"agree" validate:"required"`
	News   bool     `form:"news"`
	Tint   tint     `form:"tint" validate:"required"`
	Plan   string   `form:"plan" validate:"oneof=free pro"`
	Colors []string `form:"colors[]" validate:"required,max=2"`
	Sizes  []int    `form:"sizes[]"`
	Gloss  bool     `form:"finish[]" value:"gloss" validate:"required"`
	Matte  bool     `form:"finish[]" value:"matte"`
}

// valueOf formats the fields that read the input, nil for an empty pointer.
func valueOf(m *matrix, input string) string {
	v := reflect.ValueOf(m).Elem()
	var values []string
	for i := range v.NumField() {
		if v.Type().Field(i).Tag.Get("form") != input {
			continue
		}
		f := v.Field(i)
		if f.Kind() == reflect.Pointer {
			if f.IsNil() {
				values = append(values, "nil")
				continue
			}
			f = f.Elem()
		}
		values = append(values, fmt.Sprint(f.Interface()))
	}
	if len(values) == 1 {
		return values[0]
	}
	return "[" + strings.Join(values, " ") + "]"
}

// account is a form with tag rules on each kind of field.
type account struct {
	form.Form
	Name  string   `form:"name" validate:"required,min=3"`
	Email string   `form:"email" validate:"email"`
	Age   int      `form:"age" validate:"required,gte=18"`
	Count int      `form:"count" validate:"required"`
	Agree bool     `form:"agree" validate:"required"`
	Tags  []string `form:"tags[]" validate:"required,max=2"`
	Plan  string   `form:"plan" validate:"oneof=free pro"`
}

// coat is a form with a required group of bools.
type coat struct {
	form.Form
	Gloss bool `form:"coat[]" value:"gloss" validate:"required"`
	Matte bool `form:"coat[]" value:"matte"`
}

// errorsOf returns the form's error of each input that has one.
func errorsOf(f *account) map[string]string {
	got := map[string]string{}
	for _, name := range []string{"name", "email", "age", "count", "agree", "tags[]", "plan"} {
		if msg := f.Error(name); msg != "" {
			got[name] = msg
		}
	}
	return got
}

// TestValidateRequiresASentValue checks required on empty inputs, a zero and a checkbox, and the others skipping a blank.
func TestValidateRequiresASentValue(t *testing.T) {
	var a account
	if err := form.Decode(&a, lists{"name": {""}, "email": {""}, "age": {""}, "count": {"0"}, "agree": {"false"}, "tags[]": {"", ""}, "plan": {""}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"name": "is required", "age": "is required", "agree": "must be selected", "tags[]": "must have at least one selected"}
	if got := errorsOf(&a); !maps.Equal(got, want) {
		t.Fatalf("errors %v, want %v", got, want)
	}
	if a.Malformed("age") {
		t.Fatal("an empty required age is malformed")
	}
}

// TestValidateTurnsARuleIntoAMessage checks the message of each failing rule.
func TestValidateTurnsARuleIntoAMessage(t *testing.T) {
	var a account
	if err := form.Decode(&a, lists{"name": {"ab"}, "email": {"ada"}, "age": {"17"}, "count": {"1"}, "agree": {"false", "on"}, "tags[]": {"a", "b", "c"}, "plan": {"gold"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"name":   "must have at least 3 characters",
		"email":  "must be an email address",
		"age":    "must be at least 18",
		"tags[]": "must have at most 2 values",
		"plan":   "must be one of free pro",
	}
	if got := errorsOf(&a); !maps.Equal(got, want) {
		t.Fatalf("errors %v, want %v", got, want)
	}
}

// TestValidateRecordsEveryFailingRule checks each failing rule of an input adds its message, in the tag's order.
func TestValidateRecordsEveryFailingRule(t *testing.T) {
	type contact struct {
		form.Form
		Email string `form:"email" validate:"min=6,email"`
	}
	var c contact
	if err := form.Decode(&c, lists{"email": {"ab"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&c); err != nil {
		t.Fatal(err)
	}
	want := []string{"must have at least 6 characters", "must be an email address"}
	if got := c.Errors("email"); !slices.Equal(got, want) {
		t.Fatalf("errors %q, want %q", got, want)
	}
}

// TestValidateSkipsAnUntouchedOrMalformedInput checks an unused input and a parse error get no rule errors.
func TestValidateSkipsAnUntouchedOrMalformedInput(t *testing.T) {
	var a account
	if err := form.Decode(&a, lists{"name": {""}, "_unused_name": {""}, "age": {"abab"}, "count": {"2"}, "agree": {"false", "on"}, "tags[]": {"a"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"age": "must be a whole number"}
	if got := errorsOf(&a); !maps.Equal(got, want) {
		t.Fatalf("errors %v, want %v", got, want)
	}
}

// TestValidateRequiresAGroupOfBools checks required on a group with no bool set, and with another bool set.
func TestValidateRequiresAGroupOfBools(t *testing.T) {
	var c coat
	if err := form.Decode(&c, lists{"coat[]": {"", ""}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&c); err != nil {
		t.Fatal(err)
	}
	if c.Error("coat[]") != "must have at least one selected" {
		t.Fatalf("an empty group's error is %q", c.Error("coat[]"))
	}
	c = coat{}
	if err := form.Decode(&c, lists{"coat[]": {"", "matte"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&c); err != nil {
		t.Fatal(err)
	}
	if c.Error("coat[]") != "" {
		t.Fatalf("a group with matte set has the error %q", c.Error("coat[]"))
	}
}

// TestValidateRequiresAnOptionalCheckbox checks required on a *bool sent empty, false and on.
func TestValidateRequiresAnOptionalCheckbox(t *testing.T) {
	var c struct {
		form.Form
		Agree *bool `form:"agree" validate:"required"`
	}
	for _, sent := range []string{"", "false"} {
		if err := form.Decode(&c, lists{"agree": {sent}}); err != nil {
			t.Fatal(err)
		}
		if err := form.Validate(&c); err != nil {
			t.Fatal(err)
		}
		if got := c.Error("agree"); got != "must be selected" {
			t.Fatalf("a box sent %q has the error %q, want must be selected", sent, got)
		}
	}
	if err := form.Decode(&c, lists{"agree": {"false", "on"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&c); err != nil {
		t.Fatal(err)
	}
	if got := c.Error("agree"); got != "" {
		t.Fatalf("a checked box has the error %q", got)
	}
}

// TestFieldRules checks the field and the error after a decode and the rules, for each test case.
func TestFieldRules(t *testing.T) {
	type testCase struct{ Description, Input, Sent, Unused, Value, Error string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/field-rules.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			src := lists{}
			if c.Sent != "-" {
				src[c.Input] = strings.Split(c.Sent, ",")
			}
			if c.Unused == "yes" {
				src["_unused_"+c.Input] = []string{""} // the table's names are flat, so the prefix leads
			}
			var m matrix
			if err := form.Decode(&m, src); err != nil {
				t.Fatal(err)
			}
			if err := form.Validate(&m); err != nil {
				t.Fatal(err)
			}
			if got := valueOf(&m, c.Input); got != c.Value {
				t.Errorf("the field holds %s, want %s", got, c.Value)
			}
			if got := m.Error(c.Input); got != c.Error {
				t.Errorf("the error is %q, want %q", got, c.Error)
			}
		})
	}
}

// TestValidateReportsARuleItCannotRun checks an unknown rule returns an error instead of a panic.
func TestValidateReportsARuleItCannotRun(t *testing.T) {
	var f struct {
		form.Form
		Name string `form:"name" validate:"nosuchrule"`
	}
	if err := form.Decode(&f, lists{"name": {"Ada"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&f); err == nil {
		t.Fatal("an unknown rule passed")
	}
}
