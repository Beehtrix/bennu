// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/testcases"
)

// decodeCase is a test case of TestDecodeSkipsOnlyAnUntouchedEmptyInput.
type decodeCase struct{ Name, Age, Unused, Want, Message string }

// source is an event's values, one per input, for a decode.
type source map[string]string

func (s source) Value(name string) (string, bool) {
	v, ok := s[name]
	return v, ok
}

func (s source) List(name string) ([]string, bool) {
	v, ok := s[name]
	if !ok {
		return nil, false
	}
	return []string{v}, true
}

// lists supplies every submitted value of each input to decoding tests.
type lists map[string][]string

func (s lists) Value(name string) (string, bool) {
	vs := s[name]
	if len(vs) == 0 {
		return "", false
	}
	return vs[len(vs)-1], true
}

func (s lists) List(name string) ([]string, bool) {
	vs, ok := s[name]
	return vs, ok
}

// post provides two checkbox groups and a radio group for form tests.
type post struct {
	form.Form
	Colors []string `form:"colors[]"`
	Sizes  []int    `form:"sizes[]"`
	Shade  string   `form:"shade"`
}

// finish reads a form group into one bool per value.
type finish struct {
	form.Form
	Gloss bool `form:"finish[]" value:"gloss"`
	Matte bool `form:"finish[]" value:"matte"`
}

// hue defines a named string for group values.
type hue string

// sizes groups ints in a named slice type.
type sizes []int

// tint defines a named type over hue.
type tint hue

// profile is a form with a field of each kind, and an untagged one.
type profile struct {
	form.Form
	Name  string  `form:"name"`
	Age   int     `form:"age"`
	Price float64 `form:"price"`
	Agree bool    `form:"agree"`
	Nick  *string `form:"nick"`
	Notes string
}

// TestDecodeParsesEachKind fills an int, a float, a string and a checkbox from their texts.
func TestDecodeParsesEachKind(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"age": "42", "price": "9.5", "name": "Ada", "agree": "on"}); err != nil {
		t.Fatal(err)
	}
	if p.Age != 42 || p.Price != 9.5 || p.Name != "Ada" || !p.Agree {
		t.Fatalf("decoded %+v", &p)
	}
	if !p.Parsed() || !p.Used("age") {
		t.Fatalf("the form is parsed %v and its age used %v, want both", p.Parsed(), p.Used("age"))
	}
}

// TestDecodeKeepsTheFieldWhenTheTextDoesNotParse checks the kept value and the message.
func TestDecodeKeepsTheFieldWhenTheTextDoesNotParse(t *testing.T) {
	p := profile{Age: 30, Price: 1.5}
	if err := form.Decode(&p, source{"age": "forty", "price": "cheap"}); err != nil {
		t.Fatal(err)
	}
	if p.Age != 30 || p.Price != 1.5 {
		t.Fatalf("the fields became %d and %v", p.Age, p.Price)
	}
	if p.Parsed() || !p.Malformed("age") || p.Text("age") != "forty" {
		t.Fatalf("age: parsed %v, malformed %v, text %q", p.Parsed(), p.Malformed("age"), p.Text("age"))
	}
	if p.Error("age") != "must be a whole number" || p.Error("price") != "must be a number" {
		t.Fatalf("messages %q and %q", p.Error("age"), p.Error("price"))
	}
}

// TestDecodeLeavesAnInputTheClientDidNotSend checks an absent input keeps its field, a box included.
func TestDecodeLeavesAnInputTheClientDidNotSend(t *testing.T) {
	p := profile{Name: "Ada", Agree: true, Notes: "kept"}
	if err := form.Decode(&p, source{"_unused_name": ""}); err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ada" || !p.Agree || p.Notes != "kept" {
		t.Fatalf("name %q, agree %v and notes %q, want Ada, true and kept", p.Name, p.Agree, p.Notes)
	}
	if p.Blank("name") || p.Used("name") {
		t.Fatalf("name is blank %v and used %v, want neither", p.Blank("name"), p.Used("name"))
	}
}

// TestDecodeRejectsAStructItCannotRead checks the error for a slice without a [] name.
func TestDecodeRejectsAStructItCannotRead(t *testing.T) {
	var tags struct {
		form.Form
		Tags []string `form:"tags"`
	}
	if err := form.Decode(&tags, source{}); err == nil {
		t.Fatal("a slice field was decoded")
	}
}

// TestDecodeFillsAnOptionalInput checks a pointer field for a well-formed text.
func TestDecodeFillsAnOptionalInput(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"nick": "ada"}); err != nil {
		t.Fatal(err)
	}
	if p.Nick == nil || *p.Nick != "ada" {
		t.Fatalf("the optional field is %v", p.Nick)
	}
}

// TestDecodeClearsAnOptionalInput checks nil and no error for an empty input.
func TestDecodeClearsAnOptionalInput(t *testing.T) {
	nick := "ada"
	p := profile{Nick: &nick}
	if err := form.Decode(&p, source{"nick": ""}); err != nil {
		t.Fatal(err)
	}
	if p.Nick != nil {
		t.Fatalf("the optional field kept %q", *p.Nick)
	}
	if got := p.Error("nick"); got != "" {
		t.Fatalf("an empty optional input got %q", got)
	}
}

// TestDecodeReadsAnOptionalCheckbox checks a *bool sent on, false and empty.
func TestDecodeReadsAnOptionalCheckbox(t *testing.T) {
	var p struct {
		form.Form
		Agree *bool `form:"agree"`
	}
	if err := form.Decode(&p, source{"agree": "on"}); err != nil {
		t.Fatal(err)
	}
	if p.Agree == nil || !*p.Agree || p.HasErrors() {
		t.Fatalf("on gave %v with errors %v, want true and none", p.Agree, p.HasErrors())
	}
	if err := form.Decode(&p, source{"agree": "false"}); err != nil {
		t.Fatal(err)
	}
	if p.Agree == nil || *p.Agree {
		t.Fatalf("false gave %v, want false", p.Agree)
	}
	if err := form.Decode(&p, source{"agree": ""}); err != nil {
		t.Fatal(err)
	}
	if p.Agree != nil {
		t.Fatalf("an empty text gave %v, want nil", *p.Agree)
	}
}

// TestDecodeSkipsOnlyAnUntouchedEmptyInput checks the age and message for each test case.
func TestDecodeSkipsOnlyAnUntouchedEmptyInput(t *testing.T) {
	for _, c := range testcases.Read[decodeCase](t, "testdata/testcases/decode.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			src := source{"age": c.Age}
			if c.Unused == "yes" {
				src["_unused_age"] = ""
			}
			p := profile{Age: 30}
			if err := form.Decode(&p, src); err != nil {
				t.Fatal(err)
			}
			if got := strconv.Itoa(p.Age); got != c.Want {
				t.Errorf("age %s, want %s", got, c.Want)
			}
			if got := p.Error("age"); got != c.Message {
				t.Errorf("message %q, want %q", got, c.Message)
			}
		})
	}
}

// TestDecodeReadsAList checks that Decode keeps the checked values of a group
// and discards its empty values.
func TestDecodeReadsAList(t *testing.T) {
	var p post
	if err := form.Decode(&p, lists{"colors[]": {"", "red", "", "blue"}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Colors) != 2 || p.Colors[0] != "red" || p.Colors[1] != "blue" {
		t.Fatalf("colors %q, want red and blue", p.Colors)
	}
}

// TestDecodeReadsNamedTypes checks decoding into a slice of a named type, a named slice and a type named over another.
func TestDecodeReadsNamedTypes(t *testing.T) {
	var p struct {
		form.Form
		Hues  []hue `form:"hues[]"`
		Sizes sizes `form:"sizes[]"`
		Tint  tint  `form:"tint"`
	}
	if err := form.Decode(&p, lists{"hues[]": {"", "red"}, "sizes[]": {"1", "2"}, "tint": {"dark"}}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Hues, []hue{"red"}) || !slices.Equal(p.Sizes, sizes{1, 2}) || p.Tint != "dark" {
		t.Fatalf("hues %q, sizes %v and tint %q", p.Hues, p.Sizes, p.Tint)
	}
}

// TestDecodeParsesAListOfInts checks that a bad element preserves the field
// and records a parse error, and that valid integers replace the list and clear the error.
func TestDecodeParsesAListOfInts(t *testing.T) {
	p := post{Sizes: []int{7}}
	if err := form.Decode(&p, lists{"sizes[]": {"1", "x"}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Sizes) != 1 || p.Sizes[0] != 7 {
		t.Fatalf("sizes %v, want the 7 from before", p.Sizes)
	}
	if !p.Malformed("sizes[]") || p.Error("sizes[]") != "must be a whole number" {
		t.Fatalf("sizes[]: malformed %v, error %q", p.Malformed("sizes[]"), p.Error("sizes[]"))
	}
	if err := form.Decode(&p, lists{"sizes[]": {"1", "2"}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Sizes) != 2 || p.Sizes[1] != 2 || p.Error("sizes[]") != "" {
		t.Fatalf("sizes %v and error %q, want 1, 2 and none", p.Sizes, p.Error("sizes[]"))
	}
}

// TestDecodeEmptiesAListWithNothingChecked checks that an untouched empty group
// keeps its field, while a used empty group clears it.
func TestDecodeEmptiesAListWithNothingChecked(t *testing.T) {
	p := post{Colors: []string{"red"}}
	if err := form.Decode(&p, lists{"colors[]": {"", ""}, "_unused_colors[]": {""}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Colors) != 1 || p.Used("colors[]") {
		t.Fatalf("an untouched group gave colors %q and used %v", p.Colors, p.Used("colors[]"))
	}
	if err := form.Decode(&p, lists{"colors[]": {"", ""}}); err != nil {
		t.Fatal(err)
	}
	if len(p.Colors) != 0 {
		t.Fatalf("an emptied group kept colors %q", p.Colors)
	}
}

// TestDecodeKeepsAnInputTheEventLeftOut checks that an omitted input retains
// its field, submitted text and parse error.
func TestDecodeKeepsAnInputTheEventLeftOut(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "age": "forty"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Decode(&p, source{"price": "9.5"}); err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ada" || p.Text("name") != "Ada" {
		t.Fatalf("name %q with text %q, want Ada for both", p.Name, p.Text("name"))
	}
	if p.Text("age") != "forty" || p.Error("age") != "must be a whole number" {
		t.Fatalf("age text %q and error %q, want what the first event left", p.Text("age"), p.Error("age"))
	}
}

// TestDecodeKeepsAGroupTheEventLeftOut checks that an omitted group retains
// its values and parse error and counts as unused; an unanswered radio is not blank.
func TestDecodeKeepsAGroupTheEventLeftOut(t *testing.T) {
	p := form.New(post{})
	if err := form.Decode(&p, lists{"colors[]": {"", "red"}, "sizes[]": {"x"}}); err != nil {
		t.Fatal(err)
	}
	if p.Used("shade") || p.Blank("shade") {
		t.Fatalf("a radio group with nothing checked is used %v and blank %v, want neither", p.Used("shade"), p.Blank("shade"))
	}
	if err := form.Decode(&p, lists{"shade": {"dark"}}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Colors, []string{"red"}) || p.Used("colors[]") {
		t.Fatalf("a missing group has colors %q and is used %v, want red and false", p.Colors, p.Used("colors[]"))
	}
	if p.Error("sizes[]") != "must be a whole number" {
		t.Fatalf("a missing group's error is %q", p.Error("sizes[]"))
	}
}

// TestDecodeReadsAnUnansweredRadioGroupAsBlank checks a change elsewhere, then a submit.
func TestDecodeReadsAnUnansweredRadioGroupAsBlank(t *testing.T) {
	p := form.New(post{})
	if err := form.Decode(&p, lists{"shade": {""}, "_unused_shade": {""}}); err != nil {
		t.Fatal(err)
	}
	if !p.Blank("shade") || p.Used("shade") {
		t.Fatalf("after a change elsewhere, blank %v and used %v, want blank and unused", p.Blank("shade"), p.Used("shade"))
	}
	if err := form.Decode(&p, lists{"shade": {""}}); err != nil {
		t.Fatal(err)
	}
	if !p.Blank("shade") || !p.Used("shade") {
		t.Fatalf("after a submit, blank %v and used %v, want both", p.Blank("shade"), p.Used("shade"))
	}
}

// TestDecodeRejectsAMismatchedList checks that Decode rejects both a slice
// without a [] name and a [] name on a scalar field.
func TestDecodeRejectsAMismatchedList(t *testing.T) {
	var slice struct {
		form.Form
		Tags []string `form:"tags"`
	}
	if err := form.Decode(&slice, lists{}); err == nil {
		t.Fatal("a slice without [] in its name was decoded")
	}
	var scalar struct {
		form.Form
		Tag string `form:"tag[]"`
	}
	if err := form.Decode(&scalar, lists{}); err == nil {
		t.Fatal("a [] name on a string field was decoded")
	}
}

// TestDecodeRejectsAFieldItCannotSet checks that Decode rejects unexported
// tagged fields and lists of bools.
func TestDecodeRejectsAFieldItCannotSet(t *testing.T) {
	var hidden struct {
		form.Form
		name string `form:"name"`
	}
	if err := form.Decode(&hidden, source{"name": "Ada"}); err == nil {
		t.Fatal("an unexported field was decoded")
	}
	var flags struct {
		form.Form
		Flags []bool `form:"flags[]"`
	}
	if err := form.Decode(&flags, lists{"flags[]": {"on"}}); err == nil {
		t.Fatal("a list of bools was decoded")
	}
}

// TestDecodeReadsABoolPerValue checks that submitted values set their bools,
// missing or untouched groups keep them, and emptied groups clear them.
func TestDecodeReadsABoolPerValue(t *testing.T) {
	var p finish
	if err := form.Decode(&p, lists{"finish[]": {"", "gloss", ""}}); err != nil {
		t.Fatal(err)
	}
	if !p.Gloss || p.Matte {
		t.Fatalf("gloss %v and matte %v, want true and false", p.Gloss, p.Matte)
	}
	if err := form.Decode(&p, lists{}); err != nil {
		t.Fatal(err)
	}
	if err := form.Decode(&p, lists{"finish[]": {"", ""}, "_unused_finish[]": {""}}); err != nil {
		t.Fatal(err)
	}
	if !p.Gloss {
		t.Fatal("a missing or untouched group cleared gloss")
	}
	if err := form.Decode(&p, lists{"finish[]": {"", ""}}); err != nil {
		t.Fatal(err)
	}
	if p.Gloss || p.Matte {
		t.Fatalf("an emptied group left gloss %v and matte %v", p.Gloss, p.Matte)
	}
}

// TestDecodeRejectsAValueTagItCannotRead checks rejection of value: tags on strings,
// on names without [], and on bools sharing a name with a slice.
func TestDecodeRejectsAValueTagItCannotRead(t *testing.T) {
	var onString struct {
		form.Form
		Tint string `form:"tint[]" value:"dark"`
	}
	if err := form.Decode(&onString, lists{}); err == nil {
		t.Fatal("a value: tag on a string was decoded")
	}
	var plainName struct {
		form.Form
		Gloss bool `form:"gloss" value:"gloss"`
	}
	if err := form.Decode(&plainName, lists{}); err == nil {
		t.Fatal("a value: tag on a plain name was decoded")
	}
	var mixed struct {
		form.Form
		Colors []string `form:"colors[]"`
		Red    bool     `form:"colors[]" value:"red"`
	}
	if err := form.Decode(&mixed, lists{}); err == nil {
		t.Fatal("one name read into a slice and into a bool was decoded")
	}
}
