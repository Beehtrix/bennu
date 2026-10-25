// Package form finds and rewrites template form elements that name the object being edited.
package form

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/templsrc"
)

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

// Input holds a text input's value attribute, which displays the text of a form field.
type Input struct {
	attr *parser.ExpressionAttribute
}

// ParseInputs returns a text input's value expressions from its attributes and conditional
// attribute branches. It returns none for other elements, checkboxes or radio buttons.
func ParseInputs(e *parser.Element) []Input {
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

// Update replaces the value expression with expr.
func (in Input) Update(expr string) {
	in.attr.Expression.Value = expr
}
