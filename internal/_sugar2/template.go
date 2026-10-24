package sugar2

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// liveTemplate is a live template.
type liveTemplate struct {
	src templsrc.Template
	pkg gosrc.Package
	lv  string
}

// LvParam returns the name of the template's bennu.Ctx parameter.
func (t liveTemplate) LvParam() string {
	return t.lv
}

// LookupParam finds a template parameter by name.
func (t liveTemplate) LookupParam(name string) (gosrc.Param, bool) {
	for _, p := range t.src.Params {
		if p.Name == name {
			return p, true
		}
	}
	return gosrc.Param{}, false
}

// parseLiveTemplates extracts the live templates from the file.
func parseLiveTemplates(tf *parser.TemplateFile, pkg gosrc.Package) ([]liveTemplate, error) {
	imports, err := templsrc.Imports(tf)
	if err != nil {
		return nil, err
	}
	var liveTemplates []liveTemplate
	for _, n := range tf.Nodes {
		node, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		t, err := templsrc.ParseTemplate(node, imports)
		if err != nil {
			continue
		}
		lv, ok := t.Lv()
		if !ok {
			continue
		}
		liveTemplates = append(liveTemplates, liveTemplate{src: t, lv: lv, pkg: pkg})
	}
	return liveTemplates, nil
}

// Handlers returns the template's event handlers, in document order.
func (t liveTemplate) Handlers() []eventHandler {
	var handlers []eventHandler
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		handlers = append(handlers, parseEventHandlers(&e.Attributes)...)
		return walkElement(e)
	}
	_ = t.src.Node.Visit(v)
	return handlers
}

// LookupHandlerMethod resolves a method's signature from the package scan: the
// selector's first name is a template parameter, and its fields lead to the receiver's type.
func (t liveTemplate) LookupHandlerMethod(method string) (gosrc.Signature, bool) {
	// TODO: Support methods in other packages.
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return gosrc.Signature{}, false
	}
	// TODO: Symbol tables for nested scopes would support the receiver being a local variable
	// that aliases a state parameter field.
	root, ok := t.LookupParam(sel.Path[0])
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
