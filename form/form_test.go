// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"slices"
	"testing"

	"github.com/bilus/bennu/form"
)

// TestAZeroFormRendersEmpty checks a zero form has no text, no error messages and
// no used input.
func TestAZeroFormRendersEmpty(t *testing.T) {
	var f form.Form
	if f.Text("email") != "" || f.Error("email") != "" {
		t.Fatalf("a zero form gave %q and %q", f.Text("email"), f.Error("email"))
	}
	if f.Used("email") || f.HasErrors() || !f.Parsed() {
		t.Fatalf("a zero form has used=%v hasErrors=%v parsed=%v", f.Used("email"), f.HasErrors(), f.Parsed())
	}
}

// TestASeededFormIsUnused checks seeded text renders and seeding leaves the input
// unused.
func TestASeededFormIsUnused(t *testing.T) {
	f := form.NewForm(map[string]string{"email": "ada@example.com"})
	if got := f.Text("email"); got != "ada@example.com" {
		t.Fatalf("seeded text is %q", got)
	}
	if f.Used("email") {
		t.Fatal("seeding made the input used")
	}
}

// TestADecodedFormKeepsWhatTheUserTyped checks a decode keeps the typed text
// and marks the bad field.
func TestADecodedFormKeepsWhatTheUserTyped(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "age": "12a"}); err != nil {
		t.Fatal(err)
	}
	if got := p.Text("age"); got != "12a" {
		t.Fatalf("the text is %q, want what was typed", got)
	}
	if !p.Used("age") || !p.HasErrors() || p.Parsed() {
		t.Fatalf("decoded form: used=%v hasErrors=%v parsed=%v", p.Used("age"), p.HasErrors(), p.Parsed())
	}
	if !p.Malformed("age") || p.Malformed("name") {
		t.Fatalf("malformed: age=%v name=%v", p.Malformed("age"), p.Malformed("name"))
	}
	if got := p.Error("age"); got != "must be a whole number" {
		t.Fatalf("the message is %q", got)
	}
}

// TestARulesErrorFollowsTheParseError checks a malformed input keeps its parse error first.
func TestARulesErrorFollowsTheParseError(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "age": "12a"}); err != nil {
		t.Fatal(err)
	}
	p.AddError("age", "must be 18 or older")
	if got := p.Error("age"); got != "must be a whole number" {
		t.Fatalf("the first error is %q, want the parse error", got)
	}
	if got, want := p.Errors("age"), []string{"must be a whole number", "must be 18 or older"}; !slices.Equal(got, want) {
		t.Fatalf("the errors are %q, want %q", got, want)
	}
}

// TestAddedErrorsLeaveTheFormParsed checks a handler's message leaves every field
// parsed.
func TestAddedErrorsLeaveTheFormParsed(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada"}); err != nil {
		t.Fatal(err)
	}
	p.AddError("name", "is already registered")
	if !p.HasErrors() {
		t.Fatal("an added message left the form without errors")
	}
	if !p.Parsed() || p.Malformed("name") {
		t.Fatal("an added message marked the field as malformed")
	}
}

// TestBlankIsSubmittedAndEmpty checks blank means sent and empty, not missing.
func TestBlankIsSubmittedAndEmpty(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": ""}); err != nil {
		t.Fatal(err)
	}
	if !p.Blank("name") {
		t.Fatal("an empty field is not blank")
	}
	if p.Blank("age") {
		t.Fatal("a field nobody sent is blank")
	}
}

// TestUsedReadsTheUnusedMarkers checks an input marked unused is not used, and
// the rest are.
func TestUsedReadsTheUnusedMarkers(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "age": "", "_unused_age": ""}); err != nil {
		t.Fatal(err)
	}
	if !p.Used("name") || p.Used("age") {
		t.Fatalf("used: name=%v age=%v", p.Used("name"), p.Used("age"))
	}
	var zero form.Form
	if zero.Used("name") {
		t.Fatal("an input of a form nobody submitted is used")
	}
}

// TestUsedIsFalseForAnUntaggedName checks a name that no field reads.
func TestUsedIsFalseForAnUntaggedName(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "other": "x"}); err != nil {
		t.Fatal(err)
	}
	if p.Used("other") {
		t.Fatal("an input that no field reads counts as used")
	}
}
