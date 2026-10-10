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
	parseErrs map[string]string       // each malformed input's parse error
	errs      map[string][]fieldError // each input's added errors, in the order added
	used      map[string]bool         // the inputs the client counts as used
	base      baseline                // the field values behind the texts
	epoch     int                     // a sync keeps the errors of this epoch
}

// fieldError is an input's added error, with the epoch that added it.
type fieldError struct {
	msg   string
	epoch int
}

func newFieldError(msg string, epoch int) fieldError { return fieldError{msg: msg, epoch: epoch} }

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
	return newForm(texts, map[string]string{}, nil, baseline{})
}

// newForm initializes a Form with its texts, parse errors, used inputs and baseline.
func newForm(texts, parseErrs map[string]string, used map[string]bool, base baseline) Form {
	return Form{texts: texts, parseErrs: parseErrs, used: used, base: base}
}

// Text is the input's text, for its value attribute.
func (f *Form) Text(name string) string { return f.texts[name] }

// Error is the input's first error, its parse error when its text did not parse, or empty.
func (f *Form) Error(name string) string {
	if msg, ok := f.parseErrs[name]; ok {
		return msg
	}
	if errs := f.errs[name]; len(errs) > 0 {
		return errs[0].msg
	}
	return ""
}

// Errors returns every error of the input, the parse error first.
func (f *Form) Errors(name string) []string {
	var msgs []string
	if msg, ok := f.parseErrs[name]; ok {
		msgs = append(msgs, msg)
	}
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
func (f *Form) Used(name string) bool { return f.used[name] }

// Parsed reports whether every field parsed.
func (f *Form) Parsed() bool { return len(f.parseErrs) == 0 }

// Malformed reports whether the input's text did not parse.
func (f *Form) Malformed(name string) bool {
	_, ok := f.parseErrs[name]
	return ok
}

// HasErrors reports whether the form has a validation error.
func (f *Form) HasErrors() bool { return len(f.parseErrs) > 0 || len(f.errs) > 0 }

// AddError appends a message to the input's errors, keeping a repeated message once.
func (f *Form) AddError(name, msg string) {
	if parsed, ok := f.parseErrs[name]; ok && parsed == msg {
		return
	}
	if f.errs == nil {
		f.errs = map[string][]fieldError{}
	}
	errs := f.errs[name]
	if i := slices.IndexFunc(errs, func(e fieldError) bool { return e.msg == msg }); i >= 0 {
		errs[i] = newFieldError(msg, f.epoch)
		return
	}
	f.errs[name] = append(errs, newFieldError(msg, f.epoch))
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

// dropStale drops the input's parse error and its errors of earlier epochs.
func (f *Form) dropStale(name string) {
	delete(f.parseErrs, name)
	kept := slices.DeleteFunc(slices.Clone(f.errs[name]), func(e fieldError) bool { return e.epoch < f.epoch })
	if len(kept) == 0 {
		delete(f.errs, name)
	} else {
		f.errs[name] = kept
	}
}
