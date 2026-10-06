// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
)

// CheckboxHiddenInput inserts a hidden input before each named checkbox lacking one.
// The hidden value is false, or empty for a [] name.
func CheckboxHiddenInput() Transform {
	return newTransform("checkbox-hidden-input", func(tf *parser.TemplateFile, _ gosrc.Package) error {
		v := visitor.New()
		walkTemplate := v.HTMLTemplate
		v.HTMLTemplate = func(n *parser.HTMLTemplate) error {
			n.Children = withHiddenInputs(n.Children)
			return walkTemplate(n)
		}
		walkElement := v.Element
		v.Element = func(n *parser.Element) error {
			n.Children = withHiddenInputs(n.Children)
			return walkElement(n)
		}
		walkFor := v.ForExpression
		v.ForExpression = func(n *parser.ForExpression) error {
			n.Children = withHiddenInputs(n.Children)
			return walkFor(n)
		}
		walkIf := v.IfExpression
		v.IfExpression = func(n *parser.IfExpression) error {
			for _, nodes := range branchesOf(n) {
				*nodes = withHiddenInputs(*nodes)
			}
			return walkIf(n)
		}
		walkSwitch := v.SwitchExpression
		v.SwitchExpression = func(n *parser.SwitchExpression) error {
			for i := range n.Cases {
				n.Cases[i].Children = withHiddenInputs(n.Cases[i].Children)
			}
			return walkSwitch(n)
		}
		return tf.Visit(v)
	})
}

// withHiddenInputs is the nodes with a hidden input before each checkbox lacking one.
func withHiddenInputs(nodes []parser.Node) []parser.Node {
	out := make([]parser.Node, 0, len(nodes))
	for _, n := range nodes {
		if name, ok := checkboxName(n); ok && !followsHiddenInput(out, name) {
			out = append(out, hiddenInput(n.(*parser.Element), name))
		}
		out = append(out, n)
	}
	return out
}

// checkboxName is the constant name of an input with the constant type checkbox.
func checkboxName(n parser.Node) (string, bool) {
	e, ok := n.(*parser.Element)
	if !ok || e.Name != "input" || constantAttribute(e, "type") != "checkbox" {
		return "", false
	}
	name := constantAttribute(e, "name")
	return name, name != ""
}

// followsHiddenInput reports whether the nodes end in a hidden input for the name.
func followsHiddenInput(nodes []parser.Node, name string) bool {
	for i := len(nodes) - 1; i >= 0; i-- {
		if _, ok := nodes[i].(*parser.Whitespace); ok {
			continue
		}
		e, ok := nodes[i].(*parser.Element)
		return ok && e.Name == "input" && constantAttribute(e, "type") == "hidden" && constantAttribute(e, "name") == name
	}
	return false
}

// constantAttribute is the element's constant attribute value, or empty without one.
func constantAttribute(e *parser.Element, key string) string {
	for _, a := range e.Attributes {
		if c, ok := a.(*parser.ConstantAttribute); ok && c.Key.String() == key {
			return c.Value
		}
	}
	return ""
}

// hiddenInput creates a hidden input that sends false, or an empty value for a [] name.
// It copies the box's disabled attribute.
func hiddenInput(box *parser.Element, name string) *parser.Element {
	value := "false"
	if strings.HasSuffix(name, "[]") {
		value = ""
	}
	attrs := []parser.Attribute{
		&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "type"}, Value: "hidden"},
		&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "name"}, Value: name},
		&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "value"}, Value: value},
	}
	if disabled, ok := disabledAttribute(box); ok {
		attrs = append(attrs, disabled)
	}
	return &parser.Element{Name: "input", Attributes: attrs}
}

// disabledAttribute copies the box's disabled attribute and reports whether it exists.
func disabledAttribute(box *parser.Element) (parser.Attribute, bool) {
	for _, a := range box.Attributes {
		var key parser.AttributeKey
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			key = a.Key
		case *parser.BoolConstantAttribute:
			key = a.Key
		case *parser.BoolExpressionAttribute:
			key = a.Key
		case *parser.ExpressionAttribute:
			key = a.Key
		}
		if key != nil && key.String() == "disabled" {
			return a.Copy(), true
		}
	}
	return nil, false
}
