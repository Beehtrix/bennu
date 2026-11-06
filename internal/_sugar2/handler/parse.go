package handler

import (
	"fmt"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/livegen"
)

// Parse returns an element's successfully parsed handlers and an error for each handler that failed.
// For a form element, pass its form scope as sc: the form's own handlers use it to find their field.
func Parse(e *parser.Element, sc *scope.Scope, info gocode.TypeInfo) ([]Handler, []error) {
	var handlers []Handler
	var errs []error
	for _, h := range find(e.Name, &e.Attributes) {
		site, err := h.parse(sc, info)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		handlers = append(handlers, site)
	}
	return handlers, errs
}

// parse sets the handler's scope, parsed call and key. The key's form field uses the innermost
// enclosing form's for expression exactly as written, or an empty string if there is none.
func (h Handler) parse(sc *scope.Scope, info gocode.TypeInfo) (Handler, error) {
	call, err := info.ParseCall(h.Expr(), sc)
	if err != nil {
		return Handler{}, err
	}
	formFor, _ := sc.Form()
	key, err := handlerKey(h.element, h.Event(), call.Method, formFor)
	if err != nil {
		return Handler{}, err
	}
	h.Scope, h.Call, h.Key = sc, call, key
	return h, nil
}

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
func handlerKey(element, event, method, formFor string) (string, error) {
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return "", fmt.Errorf("%s: want a method of the template's state, of a form field in it, or of a loop's element", method)
	}
	field, err := decodedField(element, event, strings.Join(sel.Path[1:], "."), fieldPath(formFor))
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
