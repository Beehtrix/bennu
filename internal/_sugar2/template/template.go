// Package template reads a file's live templates along with their handlers and scopes.
package template

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/_sugar2/form"
	"github.com/bilus/bennu/internal/_sugar2/handler"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// Template stores a live template with its package scan and parameter scope.
type Template struct {
	src   templsrc.Template
	pkg   gosrc.Package
	scope *scope.Scope
}

// Handler pairs a template handler with the scope where it was found.
type Handler struct {
	handler.Handler
	Scope   *scope.Scope
	FormFor string // original for expression on the handler's form; empty for other elements
}

// Parse gathers the live templates in the file.
func Parse(tf *parser.TemplateFile, pkg gosrc.Package) ([]Template, error) {
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return nil, err
	}
	var templates []Template
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, err := templsrc.ParseTemplate(node, imports)
		if err != nil {
			continue
		}
		if _, ok := t.Lv(); !ok {
			continue
		}
		templates = append(templates, Template{src: t, pkg: pkg, scope: scope.NewTemplate(t.Params)})
	}
	return templates, nil
}

// Package returns the template's package scan.
func (t Template) Package() gosrc.Package {
	return t.pkg
}

// Form pairs a template form with the scope where it was found.
type Form struct {
	form.Form
	Scope *scope.Scope
}

// Forms collects forms that name the object being edited, preserving their order in the template.
func (t Template) Forms() []Form {
	var forms []Form
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		if f, ok := form.Parse(e); ok {
			forms = append(forms, Form{Form: f, Scope: t.scope})
		}
		return walkElement(e)
	}
	_ = t.src.Node.Visit(v)
	return forms
}

// Input holds a template's text input inside a form, along with its scope and the form's original for expression.
type Input struct {
	form.Input
	FormFor string
	Scope   *scope.Scope
}

// Inputs returns value expressions for text inputs inside forms, keeping their order in the template.
func (t Template) Inputs() []Input {
	var inputs []Input
	var forms []form.Form // forms enclosing the current element, with the innermost at the end
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		if f, ok := form.Parse(e); ok {
			forms = append(forms, f)
			defer func() { forms = forms[:len(forms)-1] }()
		}
		if len(forms) > 0 {
			for _, in := range form.ParseInputs(e) {
				inputs = append(inputs, Input{Input: in, FormFor: forms[len(forms)-1].Field(), Scope: t.scope})
			}
		}
		return walkElement(e)
	}
	_ = t.src.Node.Visit(v)
	return inputs
}

// Handlers collects event handlers in template order.
func (t Template) Handlers() []Handler {
	var handlers []Handler
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		formFor := ""
		if f, ok := form.Parse(e); ok {
			formFor = f.Field()
		}
		for _, h := range handler.Parse(e.Name, &e.Attributes) {
			handlers = append(handlers, Handler{Handler: h, Scope: t.scope, FormFor: formFor})
		}
		return walkElement(e)
	}
	_ = t.src.Node.Visit(v)
	return handlers
}

// Scope returns the template scope that serves as the root for its handlers' scopes.
func (t Template) Scope() *scope.Scope {
	return t.scope
}

// Prepend inserts a node ahead of the template's children.
func (t Template) Prepend(n parser.Node) {
	t.src.Node.Children = slices.Insert(t.src.Node.Children, 0, n)
}
