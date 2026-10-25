// Package form finds the form elements of a template that name the object they edit, and rewrites them in place.
package form

import parser "github.com/a-h/templ/parser/v2"

// Form holds a form element's for attribute, the one that names the object the form edits.
type Form struct {
	attr *parser.ExpressionAttribute
}

// Parse returns the element's form, false for an element other than a form with a for expression.
func Parse(e *parser.Element) (Form, bool) {
	if e.Name != "form" {
		return Form{}, false
	}
	for _, a := range e.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "for" {
			return Form{attr: x}, true
		}
	}
	return Form{}, false
}

// Field returns the for expression as written, such as s.Profile.
func (f Form) Field() string {
	return f.attr.Expression.Value
}

// Update changes the for expression to expr.
func (f Form) Update(expr string) {
	f.attr.Expression.Value = expr
}
