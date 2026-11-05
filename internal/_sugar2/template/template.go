// Package template reads a file's live templates, validates their sites and records their scopes.
package template

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/_sugar2/component"
	"github.com/bilus/bennu/internal/_sugar2/form"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/handler"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/templsrc"
)

// Template holds a live template, its parameter scope and the sites that passed validation.
// It also holds any errors found while reading the template.
type Template struct {
	src        templsrc.Template
	scope      *scope.Scope
	forms      []form.Form
	handlers   []handler.Handler
	inputs     []form.Input
	components []component.Component
	errs       []error
}

// Parse gathers the live templates in a file, validating each template's sites and recording its errors.
func Parse(tf *parser.TemplateFile, info gocode.TypeInfo) ([]*Template, error) {
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return nil, err
	}
	var templates []*Template
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		src, err := templsrc.ParseTemplate(node, imports)
		if err != nil {
			continue
		}
		if _, ok := src.Lv(); !ok {
			continue
		}
		t := &Template{src: src, scope: scope.NewTemplate(src.Params)}
		t.collect(info)
		templates = append(templates, t)
	}
	return templates, nil
}

// collect makes one pass through the template, saving every valid site and an error for each invalid site.
func (t *Template) collect(info gocode.TypeInfo) {
	cur := t.scope // the scope of the element currently being visited
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		own := "" // this element's for expression, if the element is a valid form
		f, ok, err := form.Parse(e, cur, info)
		if err != nil {
			t.errs = append(t.errs, err)
		} else if ok {
			own = f.Field()
			t.forms = append(t.forms, f)
		}
		handlers, errs := handler.Parse(e, cur, info, own)
		t.handlers = append(t.handlers, handlers...)
		t.errs = append(t.errs, errs...)
		inputs, errs := form.ParseInputs(e, cur, info)
		t.inputs = append(t.inputs, inputs...)
		t.errs = append(t.errs, errs...)
		if own != "" {
			outer := cur
			cur = f.Scope
			defer func() { cur = outer }()
		}
		return walkElement(e)
	}
	walkCall := v.TemplElementExpression
	v.TemplElementExpression = func(n *parser.TemplElementExpression) error {
		c, ok, err := component.Parse(n, cur)
		if err != nil {
			t.errs = append(t.errs, err)
		} else if ok {
			t.components = append(t.components, c)
		}
		return walkCall(n)
	}
	_ = t.src.Node.Visit(v)
}

// Forms returns forms whose for expression names a form struct, preserving their order in the template.
func (t *Template) Forms() []form.Form { return t.forms }

// Handlers returns event handlers with valid calls and keys, preserving their order in the template.
func (t *Template) Handlers() []handler.Handler { return t.handlers }

// Inputs returns text inputs inside forms with tagged fields as their values, preserving their order in the template.
func (t *Template) Inputs() []form.Input { return t.inputs }

// Components returns the live component calls, in template order.
func (t *Template) Components() []component.Component { return t.components }

// Errors returns errors encountered while reading the template, ordered by where their sites appear.
func (t *Template) Errors() []error { return t.errs }

// Scope returns the template's scope, the root of its handlers' scopes.
func (t *Template) Scope() *scope.Scope { return t.scope }

// Prepend puts a node before the template's children.
func (t *Template) Prepend(n parser.Node) {
	t.src.Node.Children = slices.Insert(t.src.Node.Children, 0, n)
}
