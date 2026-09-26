// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"strconv"
	"testing"

	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/internal/scenarios"
)

// decodeCase is a test case of TestDecodeSkipsOnlyAnUntouchedEmptyInput.
type decodeCase struct{ Name, Age, Unused, Want, Message string }

// source is an event's values, for a decode.
type source map[string]string

func (s source) Value(name string) (string, bool) {
	v, ok := s[name]
	return v, ok
}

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
		t.Fatalf("decoded %+v", p)
	}
	if !p.Parsed() || !p.Dirty() {
		t.Fatalf("the form is parsed %v and dirty %v, want both", p.Parsed(), p.Dirty())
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

// TestDecodeLeavesAnInputTheClientDidNotSend checks an absent input keeps a field and unchecks a box.
func TestDecodeLeavesAnInputTheClientDidNotSend(t *testing.T) {
	p := profile{Name: "Ada", Agree: true, Notes: "kept"}
	if err := form.Decode(&p, source{form.UnusedKey("name"): ""}); err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ada" || p.Agree || p.Notes != "kept" {
		t.Fatalf("name %q, agree %v and notes %q, want Ada, false and kept", p.Name, p.Agree, p.Notes)
	}
	if p.Blank("name") || p.Used("name") {
		t.Fatalf("name is blank %v and used %v, want neither", p.Blank("name"), p.Used("name"))
	}
}

// TestDecodeRejectsAStructItCannotRead checks three errors: a slice field, no Form, a value.
func TestDecodeRejectsAStructItCannotRead(t *testing.T) {
	var tags struct {
		form.Form
		Tags []string `form:"tags"`
	}
	if err := form.Decode(&tags, source{}); err == nil {
		t.Fatal("a slice field was decoded")
	}
	var plain struct {
		Name string `form:"name"`
	}
	if err := form.Decode(&plain, source{}); err == nil {
		t.Fatal("a struct without form.Form was decoded")
	}
	if err := form.Decode(profile{}, source{}); err == nil {
		t.Fatal("a value was decoded")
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

// TestDecodeSkipsOnlyAnUntouchedEmptyInput checks the age and message for each test case.
func TestDecodeSkipsOnlyAnUntouchedEmptyInput(t *testing.T) {
	for _, c := range scenarios.Read[decodeCase](t, "testdata/scenarios/decode.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			src := source{"age": c.Age}
			if c.Unused == "yes" {
				src[form.UnusedKey("age")] = ""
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
