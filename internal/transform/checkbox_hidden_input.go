// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
)

// CheckboxHiddenInput puts a hidden false input before each named checkbox.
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
		return tf.Visit(v)
	})
}

// withHiddenInputs is the nodes with a hidden input before each checkbox lacking one.
func withHiddenInputs(nodes []parser.Node) []parser.Node {
	out := make([]parser.Node, 0, len(nodes))
	for _, n := range nodes {
		if name, ok := checkboxName(n); ok && !followsHiddenInput(out, name) {
			out = append(out, hiddenInput(name))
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

// hiddenInput is an input that sends false under the name.
func hiddenInput(name string) *parser.Element {
	return &parser.Element{
		Name: "input",
		Attributes: []parser.Attribute{
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "type"}, Value: "hidden"},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "name"}, Value: name},
			&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "value"}, Value: "false"},
		},
	}
}
