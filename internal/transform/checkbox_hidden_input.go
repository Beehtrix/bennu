// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package transform

import (
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
)

// checkboxHiddenInput inserts a hidden input before each named checkbox lacking one.
// The hidden value is false, or empty for a [] name.
func checkboxHiddenInput() Transform {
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
		if name, ok := checkboxName(n); ok {
			box := n.(*parser.Element)
			if !followsHiddenInput(out, name, box) {
				out = append(out, hiddenInput(box, name))
			}
		}
		out = append(out, n)
	}
	return out
}

// checkboxName is the name attribute of an input with the constant type checkbox.
func checkboxName(n parser.Node) (parser.Attribute, bool) {
	e, ok := n.(*parser.Element)
	if !ok || e.Name != "input" || constantAttribute(e, "type") != "checkbox" {
		return nil, false
	}
	return nameAttribute(e)
}

// nameAttribute returns the element's name attribute, written as nonempty text or as an expression.
func nameAttribute(e *parser.Element) (parser.Attribute, bool) {
	for _, a := range e.Attributes {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			if a.Key.String() == "name" && a.Value != "" {
				return a, true
			}
		case *parser.ExpressionAttribute:
			if a.Key.String() == "name" {
				return a, true
			}
		}
	}
	return nil, false
}

// sameName reports whether two name attributes hold the same text or the same expression.
func sameName(a, b parser.Attribute) bool {
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		b, ok := b.(*parser.ConstantAttribute)
		return ok && a.Value == b.Value
	case *parser.ExpressionAttribute:
		b, ok := b.(*parser.ExpressionAttribute)
		return ok && strings.TrimSpace(a.Expression.Value) == strings.TrimSpace(b.Expression.Value)
	}
	return false
}

// followsHiddenInput reports whether the nodes end in a hidden input for the box.
func followsHiddenInput(nodes []parser.Node, name parser.Attribute, box *parser.Element) bool {
	for i := len(nodes) - 1; i >= 0; i-- {
		if _, ok := nodes[i].(*parser.Whitespace); ok {
			continue
		}
		e, ok := nodes[i].(*parser.Element)
		if !ok || e.Name != "input" || constantAttribute(e, "type") != "hidden" {
			return false
		}
		other, ok := nameAttribute(e)
		return ok && sameName(name, other) && attributeText(e, "form") == attributeText(box, "form")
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

// hiddenInput creates the box's hidden input, with its disabled and form attributes.
func hiddenInput(box *parser.Element, name parser.Attribute) *parser.Element {
	value := "" // an expression's name may end in [], and an empty value reads as unchecked
	if c, ok := name.(*parser.ConstantAttribute); ok && !strings.HasSuffix(c.Value, "[]") {
		value = "false"
	}
	attrs := []parser.Attribute{
		&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "type"}, Value: "hidden"},
		name.Copy(),
		&parser.ConstantAttribute{Key: parser.ConstantAttributeKey{Name: "value"}, Value: value},
	}
	for _, key := range []string{"disabled", "form"} {
		if a, ok := keyedAttribute(box.Attributes, key); ok {
			attrs = append(attrs, a)
		}
	}
	return &parser.Element{Name: "input", Attributes: attrs, IndentAttrs: slices.ContainsFunc(attrs, isConditional)}
}

// isConditional reports whether a is a conditional attribute.
func isConditional(a parser.Attribute) bool {
	_, ok := a.(*parser.ConditionalAttribute)
	return ok
}

// disabledAttribute copies the element's disabled attribute and reports whether it exists.
func disabledAttribute(e *parser.Element) (parser.Attribute, bool) {
	return keyedAttribute(e.Attributes, "disabled")
}

// keyedAttribute copies the attribute with the key, keeping a condition around it.
func keyedAttribute(attrs []parser.Attribute, key string) (parser.Attribute, bool) {
	for _, a := range attrs {
		if c, ok := a.(*parser.ConditionalAttribute); ok {
			then, inThen := keyedAttribute(c.Then, key)
			other, inElse := keyedAttribute(c.Else, key)
			if inThen || inElse {
				return &parser.ConditionalAttribute{Expression: c.Expression, Then: listOf(then), Else: listOf(other)}, true
			}
			continue
		}
		if k := attributeKey(a); k != nil && k.String() == key {
			return a.Copy(), true
		}
	}
	return nil, false
}

// attributeKey returns the attribute's key, or nil for an attribute without one.
func attributeKey(a parser.Attribute) parser.AttributeKey {
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		return a.Key
	case *parser.BoolConstantAttribute:
		return a.Key
	case *parser.BoolExpressionAttribute:
		return a.Key
	case *parser.ExpressionAttribute:
		return a.Key
	}
	return nil
}

// listOf returns the attribute in a list, or no list for nil.
func listOf(a parser.Attribute) []parser.Attribute {
	if a == nil {
		return nil
	}
	return []parser.Attribute{a}
}

// attributeText returns the element's attribute with the key as written, or empty.
func attributeText(e *parser.Element, key string) string {
	a, ok := keyedAttribute(e.Attributes, key)
	if !ok {
		return ""
	}
	var b strings.Builder
	_ = a.Write(&b, 0) // writing to a strings.Builder never fails
	return b.String()
}
