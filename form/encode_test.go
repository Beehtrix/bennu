// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/form"
)

// rules is a form that records a call of its own rules.
type rules struct {
	form.Form

	Name string `form:"name"`
	ran  bool
}

func (r *rules) Validate() { r.ran = true }

// emails is a form whose rule compares two fields.
type emails struct {
	form.Form

	Email   string `form:"email"`
	Confirm string `form:"confirm"`
}

func (e *emails) Validate() {
	if e.Confirm != e.Email {
		e.AddError("confirm", "must match")
	}
}

// TestNewFillsTheTextsFromTheFields checks every kind, a zero included.
func TestNewFillsTheTextsFromTheFields(t *testing.T) {
	p := form.New(profile{Name: "Ada", Age: 0, Price: 9.5, Agree: true})
	if p.Text("name") != "Ada" || p.Text("age") != "0" || p.Text("price") != "9.5" {
		t.Fatalf("texts %q, %q and %q", p.Text("name"), p.Text("age"), p.Text("price"))
	}
	if p.Text("agree") != "true" {
		t.Fatalf("the checkbox's text is %q, want true", p.Text("agree"))
	}
	if p.Used("age") || p.HasErrors() {
		t.Fatalf("a new form has used=%v hasErrors=%v", p.Used("age"), p.HasErrors())
	}
}

// TestNewRendersAnOptionalValue checks the text of a set pointer and of nil.
func TestNewRendersAnOptionalValue(t *testing.T) {
	nick := "ada"
	p := form.New(profile{Nick: &nick})
	if got := p.Text("nick"); got != "ada" {
		t.Fatalf("the text is %q, want ada", got)
	}
	empty := form.New(profile{})
	if got := empty.Text("nick"); got != "" {
		t.Fatalf("a nil field gave %q", got)
	}
}

// ledger is a form with a field of an unsupported type.
type ledger struct {
	form.Form

	Count uint `form:"count"`
}

// TestNewPanicsOnAnUnsupportedFieldType checks the internal error and its cause.
func TestNewPanicsOnAnUnsupportedFieldType(t *testing.T) {
	defer func() {
		msg, _ := recover().(string)
		if !strings.HasPrefix(msg, "internal error: ") || !strings.Contains(msg, "ledger.Count has the unsupported field type uint") {
			t.Fatalf("the panic was %q", msg)
		}
	}()
	form.New(ledger{Count: 1})
}

// TestNewRestoresAMalformedInput checks the text, the errors and the used input.
func TestNewRestoresAMalformedInput(t *testing.T) {
	p := form.New(profile{Age: 30})
	if err := form.Decode(&p, source{"age": "thirty"}); err != nil {
		t.Fatal(err)
	}
	p = form.New(profile{Age: 30})
	if p.Text("age") != "30" || p.Malformed("age") || p.HasErrors() || p.Used("age") {
		t.Fatalf("age: text %q, malformed %v, errors %v, used %v", p.Text("age"), p.Malformed("age"), p.HasErrors(), p.Used("age"))
	}
}

// TestUpdateWritesTheTextOfAChangedField checks a handler's assignment in the input.
func TestUpdateWritesTheTextOfAChangedField(t *testing.T) {
	p := form.New(profile{Name: "Ada"})
	if err := form.Update(&p, func() { p.Name = "Grace" }); err != nil {
		t.Fatal(err)
	}
	if got := p.Text("name"); got != "Grace" {
		t.Fatalf("the text is %q, want Grace", got)
	}
}

// TestUpdateKeepsAMalformedText checks another field's text and parse error.
func TestUpdateKeepsAMalformedText(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"age": "forty", "name": "Ada"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() { p.Name = "Grace" }); err != nil {
		t.Fatal(err)
	}
	if got := p.Text("age"); got != "forty" {
		t.Fatalf("the age text is %q, want forty", got)
	}
	if !p.Malformed("age") || p.Error("age") == "" {
		t.Fatalf("age: malformed %v, error %q", p.Malformed("age"), p.Error("age"))
	}
}

// TestUpdateDropsTheOldErrorOfAChangedField checks the text and the cleared error.
func TestUpdateDropsTheOldErrorOfAChangedField(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"age": "forty"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() { p.Age = 30 }); err != nil {
		t.Fatal(err)
	}
	if p.Error("age") != "" || p.Text("age") != "30" {
		t.Fatalf("age: error %q, text %q", p.Error("age"), p.Text("age"))
	}
	if !p.Parsed() {
		t.Fatal("the age stayed malformed")
	}
}

// TestUpdateKeepsAMalformedTextForItsOwnValue checks an assignment of the kept value.
func TestUpdateKeepsAMalformedTextForItsOwnValue(t *testing.T) {
	p := form.New(profile{Age: 30})
	if err := form.Decode(&p, source{"age": "thirty"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() { p.Age = 30 }); err != nil {
		t.Fatal(err)
	}
	if p.Text("age") != "thirty" || !p.Malformed("age") {
		t.Fatalf("age: text %q, malformed %v", p.Text("age"), p.Malformed("age"))
	}
}

// TestUpdateDropsTheOldErrorOfAChangedList checks that Update clears a group's
// parse error when a handler replaces its list.
func TestUpdateDropsTheOldErrorOfAChangedList(t *testing.T) {
	var p post
	if err := form.Decode(&p, lists{"sizes[]": {"x"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() { p.Sizes = []int{1, 2} }); err != nil {
		t.Fatal(err)
	}
	if p.Error("sizes[]") != "" || !p.Parsed() {
		t.Fatalf("after the handler: error %q, parsed %v", p.Error("sizes[]"), p.Parsed())
	}
}

// TestUpdateKeepsTheErrorOfAnUnchangedList checks that an unchanged list
// retains its parse error after the handler runs.
func TestUpdateKeepsTheErrorOfAnUnchangedList(t *testing.T) {
	p := post{Sizes: []int{7}}
	if err := form.Decode(&p, lists{"sizes[]": {"1", "x"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() {}); err != nil {
		t.Fatal(err)
	}
	if p.Error("sizes[]") != "must be a whole number" || !p.Malformed("sizes[]") {
		t.Fatalf("an unchanged list has error %q and malformed %v", p.Error("sizes[]"), p.Malformed("sizes[]"))
	}
}

// TestUpdateDropsTheOldErrorOfAChangedBool checks that Update clears a group's old error
// when a handler changes a bool with a value: tag.
func TestUpdateDropsTheOldErrorOfAChangedBool(t *testing.T) {
	p := form.New(finish{})
	p.AddError("finish[]", "pick a finish")
	if err := form.Update(&p, func() { p.Gloss = true }); err != nil {
		t.Fatal(err)
	}
	if p.Error("finish[]") != "" || p.Text("finish[]") != "" {
		t.Fatalf("after the handler: error %q and text %q", p.Error("finish[]"), p.Text("finish[]"))
	}
}

// TestUpdateKeepsAnErrorTheHandlerAddsToAChangedField checks a fresh error on a field that had one before the call.
func TestUpdateKeepsAnErrorTheHandlerAddsToAChangedField(t *testing.T) {
	p := form.New(profile{Age: 30})
	p.AddError("age", "must be 18 or older")
	if err := form.Update(&p, func() {
		p.Age = 10
		p.AddError("age", "must be 18 or older")
	}); err != nil {
		t.Fatal(err)
	}
	if p.Error("age") != "must be 18 or older" {
		t.Fatalf("the handler's error became %q", p.Error("age"))
	}
}

// TestUpdateLeavesAReplacedFormAlone checks empty texts after a handler resets the form.
func TestUpdateLeavesAReplacedFormAlone(t *testing.T) {
	var p profile
	if err := form.Decode(&p, source{"name": "Ada", "age": "30"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&p, func() { p = profile{} }); err != nil {
		t.Fatal(err)
	}
	if p.Text("name") != "" || p.Text("age") != "" {
		t.Fatalf("a reset form kept %q and %q", p.Text("name"), p.Text("age"))
	}
}

// TestUpdateKeepsAnErrorTheHandlerAdded checks an error added inside the call.
func TestUpdateKeepsAnErrorTheHandlerAdded(t *testing.T) {
	p := form.New(profile{Name: "Ada"})
	if err := form.Update(&p, func() {
		p.Name = "Grace"
		p.AddError("name", "is taken")
	}); err != nil {
		t.Fatal(err)
	}
	if got := p.Error("name"); got != "is taken" {
		t.Fatalf("the error is %q, want is taken", got)
	}
}

// TestUpdateKeepsOneCopyOfARepeatedRule checks a handler that validates again leaves one copy of each message.
func TestUpdateKeepsOneCopyOfARepeatedRule(t *testing.T) {
	var a account
	if err := form.Decode(&a, lists{"name": {"ab"}, "email": {"bad"}}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	if err := form.Update(&a, func() {
		a.Name = "xy" // changed, and still too short
		if err := form.Validate(&a); err != nil {
			t.Fatal(err)
		}
	}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"name": "must have at least 3 characters", "email": "must be an email address"} {
		if got := a.Errors(name); !slices.Equal(got, []string{want}) {
			t.Errorf("the errors of %s are %q, want one %q", name, got, want)
		}
	}
}

// TestValidateRunsTheStructsRules checks the call of a form's own Validate.
func TestValidateRunsTheStructsRules(t *testing.T) {
	var r rules
	if err := form.Validate(&r); err != nil {
		t.Fatal(err)
	}
	if !r.ran {
		t.Fatal("Validate skipped the struct's rules")
	}
}

// TestValidateChecksTheTrimmedText checks required against a trimmed name.
func TestValidateChecksTheTrimmedText(t *testing.T) {
	var a account
	if err := form.Decode(&a, source{"name": "   "}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	a.Name = strings.TrimSpace(a.Name)
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	if got := a.Errors("name"); !slices.Equal(got, []string{"is required"}) {
		t.Fatalf("the errors are %q, want is required", got)
	}
	if got := a.Text("name"); got != "" {
		t.Fatalf("the text is %q, want it empty", got)
	}
}

// TestValidateDropsTheErrorOfAFilledField checks a required name set by code.
func TestValidateDropsTheErrorOfAFilledField(t *testing.T) {
	var a account
	if err := form.Decode(&a, source{"name": ""}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	a.Name = "Anonymous"
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	if got := a.Errors("name"); len(got) > 0 {
		t.Fatalf("the filled name has the errors %q", got)
	}
}

// TestValidateChecksAReplacedMalformedNumber checks gte against the new age.
func TestValidateChecksAReplacedMalformedNumber(t *testing.T) {
	var a account
	if err := form.Decode(&a, source{"age": "thirty"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	a.Age = 10
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	if got := a.Errors("age"); !slices.Equal(got, []string{"must be at least 18"}) {
		t.Fatalf("the errors are %q, want must be at least 18", got)
	}
	if got := a.Text("age"); got != "10" {
		t.Fatalf("the text is %q, want 10", got)
	}
}

// TestValidateDropsAStaleErrorOfAnUnchangedField checks a rule over two fields.
func TestValidateDropsAStaleErrorOfAnUnchangedField(t *testing.T) {
	var e emails
	if err := form.Decode(&e, source{"email": "Ada@example.com", "confirm": "ada@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&e); err != nil {
		t.Fatal(err)
	}
	e.Email = strings.ToLower(e.Email)
	if err := form.Validate(&e); err != nil {
		t.Fatal(err)
	}
	if e.HasErrors() {
		t.Fatalf("the confirmation kept the errors %q", e.Errors("confirm"))
	}
}

// TestValidateKeepsARepeatedParseError checks AddError with the parse error's message.
func TestValidateKeepsARepeatedParseError(t *testing.T) {
	var a account
	if err := form.Decode(&a, source{"age": "thirty"}); err != nil {
		t.Fatal(err)
	}
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	a.AddError("age", "must be a whole number")
	if err := form.Validate(&a); err != nil {
		t.Fatal(err)
	}
	if got := a.Errors("age"); !slices.Equal(got, []string{"must be a whole number"}) {
		t.Fatalf("the errors are %q, want the parse error", got)
	}
}

// TestSyncWithWritesAChangedField checks a field set outside the form's events.
func TestSyncWithWritesAChangedField(t *testing.T) {
	p := form.New(profile{Name: "Ada"})
	p.Name = "Grace"
	if err := p.SyncWith(&p); err != nil {
		t.Fatal(err)
	}
	if got := p.Text("name"); got != "Grace" {
		t.Fatalf("the text is %q, want Grace", got)
	}
}

// TestSyncWithRejectsAnotherStruct checks a struct that embeds another form.
func TestSyncWithRejectsAnotherStruct(t *testing.T) {
	var a, b profile
	if err := a.SyncWith(&b); err == nil {
		t.Fatal("SyncWith accepted a struct that embeds another form")
	}
}

// TestSyncWithAllocatesNothingForAnUnchangedForm checks a form of text inputs.
func TestSyncWithAllocatesNothingForAnUnchangedForm(t *testing.T) {
	e := form.New(emails{Email: "ada@example.com", Confirm: "ada@example.com"})
	if n := testing.AllocsPerRun(100, func() { _ = e.SyncWith(&e) }); n != 0 {
		t.Fatalf("an unchanged sync allocates %v times", n)
	}
}
