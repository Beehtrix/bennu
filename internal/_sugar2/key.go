package sugar2

import (
	"fmt"
	"strings"

	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/livegen"
)

// handlerKey returns a key made from the handler's method name and the field decoded by a
// form's change or submit event, for example Save?for=Profile.
//
//	<form for={ s.Profile } phx-submit={ s.Save }>     Save?for=Profile
//	                                     ^^^^^^        ^^^^     ^^^^^^^
//	                                     method        name     the form's field
//	<form phx-change={ s.MyForm.Validate }>            Validate?for=MyForm
//	                   ^^^^^^^^^^^^^^^^^               ^^^^^^^^     ^^^^^^
//	                   method                          name         the receiver's field
//	<button phx-click={ c.Inc }>                       Inc
//	                    ^^^^^                          ^^^
//	                    method                         name alone: not a form's change or submit
func handlerKey(h template.Handler, method string) (string, error) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return "", fmt.Errorf("%s: want a method of the template's state, of a form field in it, or of a loop's element", method)
	}
	field, err := decodedField(h.Element(), h.Event(), strings.Join(sel.Path[1:], "."), fieldPath(h.FormFor))
	if err != nil {
		return "", fmt.Errorf("%s: %w", method, err)
	}
	return livegen.EntryKey(sel.Sel, field)
}

// decodedField returns the field decoded by a form's change or submit event, or an empty string.
// It uses the form's for field if present, otherwise the method's receiver field.
//
//	decodedField("form", "submit", "", "Profile")      Profile, the form's for field
//	decodedField("form", "change", "MyForm", "")       MyForm, the method's receiver field
//	decodedField("button", "click", "Stats", "")       empty: not a form's change or submit
//	decodedField("form", "change", "MyForm", "Other")  an error: the two disagree
func decodedField(element, event, own, form string) (string, error) {
	if element != "form" || (event != "change" && event != "submit") {
		return "", nil
	}
	if form != "" && own != "" && own != form {
		return "", fmt.Errorf("for names %s, but the handler is a method of %s", form, own)
	}
	if form != "" {
		return form, nil
	}
	return own, nil
}

// fieldPath returns the field after a selector's receiver (Profile in s.Profile), or an empty string.
//
//	s.Profile.Age
//	^ ^^^^^^^^^^^
//	| the field path: Profile.Age
//	the receiver, dropped
func fieldPath(selector string) string {
	sel, err := gosrc.ParseSelector(selector)
	if err != nil {
		return ""
	}
	return strings.Join(append(sel.Path[1:], sel.Sel), ".")
}
