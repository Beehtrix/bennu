// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"testing"

	"github.com/bilus/live-templ/form"
)

// TestAZeroFormRendersEmpty checks a zero form has no text, no error messages and
// no submission.
func TestAZeroFormRendersEmpty(t *testing.T) {
	var f form.Form
	if f.Text("email") != "" || f.Error("email") != "" {
		t.Fatalf("a zero form gave %q and %q", f.Text("email"), f.Error("email"))
	}
	if f.Dirty() || f.HasErrors() || !f.Parsed() {
		t.Fatalf("a zero form is dirty=%v hasErrors=%v parsed=%v", f.Dirty(), f.HasErrors(), f.Parsed())
	}
}

// TestASeededFormIsNotDirty checks seeded text renders and seeding leaves the form
// clean.
func TestASeededFormIsNotDirty(t *testing.T) {
	f := form.NewForm(map[string]string{"email": "ada@example.com"})
	if got := f.Text("email"); got != "ada@example.com" {
		t.Fatalf("seeded text is %q", got)
	}
	if f.Dirty() {
		t.Fatal("seeding made the form dirty")
	}
}

// TestAFilledFormKeepsWhatTheUserTyped checks a submission keeps the typed text
// and marks bad fields.
func TestAFilledFormKeepsWhatTheUserTyped(t *testing.T) {
	f := form.Filled(
		map[string]string{"name": "Ada", "age": "12a"},
		map[string]string{"age": "must be a whole number"},
		nil,
	)
	if got := f.Text("age"); got != "12a" {
		t.Fatalf("the text is %q, want what was typed", got)
	}
	if !f.Dirty() || !f.HasErrors() || f.Parsed() {
		t.Fatalf("filled form: dirty=%v hasErrors=%v parsed=%v", f.Dirty(), f.HasErrors(), f.Parsed())
	}
	if !f.Malformed("age") || f.Malformed("name") {
		t.Fatalf("malformed: age=%v name=%v", f.Malformed("age"), f.Malformed("name"))
	}
	if got := f.Error("age"); got != "must be a whole number" {
		t.Fatalf("the message is %q", got)
	}
}

// TestAddedErrorsLeaveTheFormParsed checks a handler's message leaves every field
// parsed.
func TestAddedErrorsLeaveTheFormParsed(t *testing.T) {
	f := form.Filled(map[string]string{"email": "ada@example.com"}, map[string]string{}, nil)
	f.AddError("email", "is already registered")
	if !f.HasErrors() {
		t.Fatal("an added message left the form without errors")
	}
	if !f.Parsed() || f.Malformed("email") {
		t.Fatal("an added message marked the field as malformed")
	}
}

// TestBlankIsSubmittedAndEmpty checks blank means sent and empty, not missing.
func TestBlankIsSubmittedAndEmpty(t *testing.T) {
	f := form.Filled(map[string]string{"name": ""}, map[string]string{}, nil)
	if !f.Blank("name") {
		t.Fatal("an empty field is not blank")
	}
	if f.Blank("email") {
		t.Fatal("a field nobody sent is blank")
	}
}

// TestUsedReadsTheUnusedMarkers checks an input marked unused is not used, and
// the rest are.
func TestUsedReadsTheUnusedMarkers(t *testing.T) {
	f := form.Filled(map[string]string{"name": "Ada", "age": ""}, map[string]string{}, map[string]bool{"age": true})
	if !f.Used("name") || f.Used("age") {
		t.Fatalf("used: name=%v age=%v", f.Used("name"), f.Used("age"))
	}
	var zero form.Form
	if zero.Used("name") {
		t.Fatal("an input of a form nobody submitted is used")
	}
}
