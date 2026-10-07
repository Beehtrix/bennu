// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import "strings"

// Form is the state of one form, embedded in the form state struct.
type Form struct {
	texts     map[string]string
	errs      map[string]string
	stamps    map[string]int // each error's count of AddError calls when it was added
	adds      int            // the count of AddError calls
	malformed map[string]bool
	unused    map[string]bool
	dirty     bool
}

// Struct is a struct that embeds Form.
type Struct interface{ isForm() }

func (Form) isForm() {}

// NewForm seeds a form with the values for inputs to render.
func NewForm(texts map[string]string) Form {
	return newForm(texts, map[string]string{}, nil, false)
}

// Filled is a helper used to populate the form after a submission.
func Filled(texts, errs map[string]string, unused map[string]bool) Form {
	return newForm(texts, errs, unused, true)
}

// newForm initializes a Form, marking inputs with errors as malformed.
func newForm(texts, errs map[string]string, unused map[string]bool, dirty bool) Form {
	f := Form{texts: texts, errs: errs, malformed: map[string]bool{}, unused: unused, dirty: dirty}
	for name := range errs {
		f.malformed[name] = true
	}
	return f
}

// Text is the input's text, for its value attribute.
func (f Form) Text(name string) string { return f.texts[name] }

// Error is the message for the input, empty when it has none.
func (f Form) Error(name string) string { return f.errs[name] }

// Blank reports whether the input was sent empty.
func (f Form) Blank(name string) bool {
	text, sent := f.texts[name]
	return sent && text == ""
}

// Dirty reports whether the browser has submitted this form.
func (f Form) Dirty() bool { return f.dirty }

// Used reports whether the client counts the input as used.
func (f Form) Used(name string) bool { return f.dirty && !f.unused[name] }

// Parsed reports whether every field parsed.
func (f Form) Parsed() bool { return len(f.malformed) == 0 }

// Malformed reports whether the input's text did not parse.
func (f Form) Malformed(name string) bool { return f.malformed[name] }

// Checked reports whether the input arrived as a checked box.
func (f Form) Checked(name string) bool {
	text := f.texts[name]
	return text == "on" || text == "true"
}

// HasErrors reports whether the form has a validation error.
func (f Form) HasErrors() bool { return len(f.errs) > 0 }

// AddError records a message for the input.
func (f *Form) AddError(name, msg string) {
	if f.errs == nil {
		f.errs = map[string]string{}
	}
	if f.stamps == nil {
		f.stamps = map[string]int{}
	}
	f.adds++
	f.errs[name] = msg
	f.stamps[name] = f.adds
}

// setText records the input's text.
func (f *Form) setText(name, text string) {
	if f.texts == nil {
		f.texts = map[string]string{}
	}
	f.texts[name] = text
}

// isList reports whether name ends in [], indicating that every value is retained.
func isList(name string) bool { return strings.HasSuffix(name, "[]") }

// clearError drops the input's validation error and its parse failure.
func (f *Form) clearError(name string) {
	delete(f.errs, name)
	delete(f.malformed, name)
}
