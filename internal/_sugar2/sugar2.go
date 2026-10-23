// Package sugar2 is a sketch of the sugar transform: it finds the sites first and rewrites them after.
package sugar2

import (
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Sugar rewrites every handler attribute of the file's live templates.
func Sugar(tf *parser.TemplateFile, _ gosrc.Package, _ formstruct.Structs) error {
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return err
	}
	for _, n := range tf.Nodes {
		t, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		lv, ok := lvOf(t, imports)
		if !ok {
			continue
		}
		for _, x := range handlers(t) {
			x.Expression.Value = onCall(lv, x.Expression.Value)
		}
	}
	return nil
}

// lvOf returns the template's lv, or false for a plain template.
func lvOf(n *parser.HTMLTemplate, imports []gosrc.Import) (string, bool) {
	t, err := templsrc.ParseTemplate(n, imports)
	if err != nil {
		return "", false
	}
	return t.Lv()
}

// handlers returns the template's phx-* expression attributes, phx-value-* excluded.
func handlers(n *parser.HTMLTemplate) []*parser.ExpressionAttribute {
	var sites []*parser.ExpressionAttribute
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		for _, a := range e.Attributes {
			if x, ok := a.(*parser.ExpressionAttribute); ok && isHandlerKey(x.Key.String()) {
				sites = append(sites, x)
			}
		}
		return walkElement(e)
	}
	_ = n.Visit(v)
	return sites
}

// isHandlerKey reports a phx-* attribute other than a phx-value-* one.
func isHandlerKey(key string) bool {
	return strings.HasPrefix(key, "phx-") && !strings.HasPrefix(key, "phx-value-")
}
