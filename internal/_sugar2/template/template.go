// Package template reads the live templates of a file, their handlers and their scopes.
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

// Template holds a live template, the package scan and the scope containing its parameters.
type Template struct {
	src   templsrc.Template
	pkg   gosrc.Package
	scope *scope.Scope
}

// Handler is a handler of the template with the scope it was found in.
type Handler struct {
	handler.Handler
	Scope *scope.Scope
}

// Parse collects the file's live templates.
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

// Package returns the scan of the template's package.
func (t Template) Package() gosrc.Package {
	return t.pkg
}

// Form is a form of the template with the scope it was found in.
type Form struct {
	form.Form
	Scope *scope.Scope
}

// Forms returns the forms that name the object they edit, in the order they appear in the template.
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

// Handlers returns the event handlers in the order they appear in the template, with their calls parsed.
func (t Template) Handlers() ([]Handler, error) {
	var handlers []Handler
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		inElement, err := handler.Parse(&e.Attributes, t.lookupHandlerMethod)
		if err != nil {
			return err
		}
		for _, h := range inElement {
			handlers = append(handlers, Handler{Handler: h, Scope: t.scope})
		}
		return walkElement(e)
	}
	if err := t.src.Node.Visit(v); err != nil {
		return nil, err
	}
	return handlers, nil
}

// lookupHandlerMethod looks up a method's signature in the package scan. It resolves the
// selector's first name in the scope, then follows its fields to find the receiver's type.
func (t Template) lookupHandlerMethod(method string) (gosrc.Signature, bool) {
	// TODO: Support methods in other packages.
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return gosrc.Signature{}, false
	}
	// TODO: Symbol tables for nested scopes would support the receiver being a local variable
	// that aliases a state parameter field.
	root, ok := t.scope.Lookup(sel.Path[0])
	if !ok {
		return gosrc.Signature{}, false
	}
	ref, ok := t.pkg.TypeAt(root.Type, sel.Path[1:]...)
	if !ok {
		return gosrc.Signature{}, false
	}
	typ, found := t.pkg.Type(ref)
	if !found {
		return gosrc.Signature{}, false
	}
	return typ.Method(sel.Sel)
}

// Scope returns the template's scope, the root of its handlers' scopes.
func (t Template) Scope() *scope.Scope {
	return t.scope
}

// Prepend puts a node before the template's children.
func (t Template) Prepend(n parser.Node) {
	t.src.Node.Children = slices.Insert(t.src.Node.Children, 0, n)
}
