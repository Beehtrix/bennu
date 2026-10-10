// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"slices"
	"strings"
)

// Form is the state of one form, embedded in the form state struct.
type Form struct {
	noCopy    noCopy // go vet reports a copied form
	texts     map[string]string
	errs      map[string][]fieldError // each input's errors, in the order added
	adds      int                     // the count of AddError calls
	malformed map[string]bool
	unused    map[string]bool
	dirty     bool
	base      baseline // the field values behind the texts
	baseAdds  int      // errors up to this count describe base
}

// fieldError is an input's error, with the count of AddError calls that added it.
type fieldError struct {
	msg   string
	stamp int // zero for a parse error
}

func newFieldError(msg string, stamp int) fieldError { return fieldError{msg: msg, stamp: stamp} }

// noCopy makes go vet report a copy of a form, as it does for a sync.Mutex.
type noCopy struct{}

// Lock and Unlock mark noCopy for go vet's copylocks check.
func (*noCopy) Lock() {}

func (*noCopy) Unlock() {}

// Struct is a pointer to a struct that embeds Form.
type Struct interface{ isForm() }

func (*Form) isForm() {}

// NewForm seeds a form with the values for inputs to render.
func NewForm(texts map[string]string) Form {
	return newForm(texts, map[string]string{}, nil, false, baseline{})
}

// newForm initializes a Form, marking inputs with errors as malformed.
func newForm(texts, errs map[string]string, unused map[string]bool, dirty bool, base baseline) Form {
	lists, malformed := map[string][]fieldError{}, map[string]bool{}
	for name, msg := range errs {
		lists[name] = []fieldError{newFieldError(msg, 0)}
		malformed[name] = true
	}
	return Form{texts: texts, errs: lists, malformed: malformed, unused: unused, dirty: dirty, base: base}
}

// Text is the input's text, for its value attribute.
func (f *Form) Text(name string) string { return f.texts[name] }

// Error is the input's first error, its parse error when its text did not parse, or empty.
func (f *Form) Error(name string) string {
	if errs := f.errs[name]; len(errs) > 0 {
		return errs[0].msg
	}
	return ""
}

// Errors returns every error of the input, in the order added.
func (f *Form) Errors(name string) []string {
	var msgs []string
	for _, e := range f.errs[name] {
		msgs = append(msgs, e.msg)
	}
	return msgs
}

// Blank reports whether the input was sent empty.
func (f *Form) Blank(name string) bool {
	text, sent := f.texts[name]
	return sent && text == ""
}

// Used reports whether the client counts the input as used.
func (f *Form) Used(name string) bool { return f.dirty && !f.unused[name] }

// Parsed reports whether every field parsed.
func (f *Form) Parsed() bool { return len(f.malformed) == 0 }

// Malformed reports whether the input's text did not parse.
func (f *Form) Malformed(name string) bool { return f.malformed[name] }

// HasErrors reports whether the form has a validation error.
func (f *Form) HasErrors() bool { return len(f.errs) > 0 }

// AddError appends a message to the input's errors, keeping a repeated message once.
func (f *Form) AddError(name, msg string) {
	if f.errs == nil {
		f.errs = map[string][]fieldError{}
	}
	f.adds++
	errs := f.errs[name]
	if i := slices.IndexFunc(errs, func(e fieldError) bool { return e.msg == msg }); i >= 0 {
		if errs[i].stamp > 0 { // a parse error keeps its stamp
			errs[i] = newFieldError(msg, f.adds)
		}
		return
	}
	f.errs[name] = append(errs, newFieldError(msg, f.adds))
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

// dropErrorsBefore drops the input's errors from before the count of AddError calls, and its parse failure.
func (f *Form) dropErrorsBefore(name string, adds int) {
	f.dropErrors(name, func(e fieldError) bool { return e.stamp <= adds })
	delete(f.malformed, name)
}

// dropAddedErrors drops every error that AddError added.
func (f *Form) dropAddedErrors() {
	for name := range f.errs {
		f.dropErrors(name, func(e fieldError) bool { return e.stamp > 0 })
	}
}

// dropErrors drops the input's errors that match drop.
func (f *Form) dropErrors(name string, drop func(fieldError) bool) {
	kept := slices.DeleteFunc(slices.Clone(f.errs[name]), drop)
	if len(kept) == 0 {
		delete(f.errs, name)
	} else {
		f.errs[name] = kept
	}
}
