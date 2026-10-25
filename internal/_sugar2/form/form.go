// Package form finds and rewrites template form elements that name the object being edited.
package form

import parser "github.com/a-h/templ/parser/v2"

// Form holds the for attribute of a form element, which names the object being edited.
type Form struct {
	attr *parser.ExpressionAttribute
}

// Parse returns a form for the element, or false unless it is a form with a for expression.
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

// Field returns the original text of the for expression, such as s.Profile.
func (f Form) Field() string {
	return f.attr.Expression.Value
}

// Update replaces the for expression with expr.
func (f Form) Update(expr string) {
	f.attr.Expression.Value = expr
}
