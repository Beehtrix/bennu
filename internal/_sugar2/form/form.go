// Package form finds and rewrites template form elements that reference the object being edited.
package form

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/templsrc"
)

// Form holds a form element's for attribute and the scope of its children.
// The attribute names the object being edited.
type Form struct {
	attr  *parser.ExpressionAttribute
	Scope *scope.Scope
}

// find returns a form for the element, or false unless it is a form with a for expression.
func find(e *parser.Element) (Form, bool) {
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

// ForField returns the original text of the for expression, such as s.Profile.
func (f Form) ForField() string {
	return f.attr.Expression.Value
}

// update replaces the for expression with expr.
func (f Form) update(expr string) {
	f.attr.Expression.Value = expr
}

// Input holds the value attribute used to display a form field's text in a text input.
type Input struct {
	attr    *parser.ExpressionAttribute
	FormFor string // the for expression exactly as written on the enclosing form
	Name    string // the name for the input, taken from the field's form tag
}

// findInputs returns a text input's value expressions from its attributes and conditional
// attribute branches. It returns none for other elements, checkboxes or radio buttons.
func findInputs(e *parser.Element) []Input {
	if e.Name != "input" || !textInput(e) {
		return nil
	}
	return parseValues(e.Attributes)
}

// parseValues gathers value expression attributes from the list, including branches of conditional attributes.
func parseValues(list []parser.Attribute) []Input {
	var inputs []Input
	for _, a := range list {
		switch a := a.(type) {
		case *parser.ConditionalAttribute:
			inputs = append(inputs, parseValues(a.Then)...)
			inputs = append(inputs, parseValues(a.Else)...)
		case *parser.ExpressionAttribute:
			if a.Key.String() == "value" {
				inputs = append(inputs, Input{attr: a})
			}
		}
	}
	return inputs
}

// textInput reports whether an input's value is text: its type must be written as text and cannot be checkbox or radio.
func textInput(e *parser.Element) bool {
	for _, a := range e.Attributes {
		if x, ok := a.(*parser.ExpressionAttribute); ok && x.Key.String() == "type" {
			return false
		}
	}
	typ := templsrc.ConstantAttribute(e, "type")
	return typ != "checkbox" && typ != "radio"
}

// Expr returns the original text of the value expression, for example s.Profile.Age.
func (in Input) Expr() string {
	return in.attr.Expression.Value
}

// update replaces the value expression with expr.
func (in Input) update(expr string) {
	in.attr.Expression.Value = expr
}
