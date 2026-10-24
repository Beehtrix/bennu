package sugar2

import (
	"slices"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// liveTemplate holds a live template and the scope containing its parameters.
type liveTemplate struct {
	src   templsrc.Template
	pkg   gosrc.Package
	scope *scope
}

// LvParam returns the template's bennu.Ctx parameter name, taken from the ctx symbol with an empty path.
func (t liveTemplate) LvParam() string {
	ctx, _ := t.scope.context(nil)
	return ctx.name
}

// parseLiveTemplates collects the file's live templates.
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
		if _, ok := t.Lv(); !ok {
			continue
		}
		liveTemplates = append(liveTemplates, liveTemplate{src: t, pkg: pkg, scope: newTemplateScope(t.Params)})
	}
	return liveTemplates, nil
}

// Handlers returns the event handlers in the order they appear in the template.
func (t liveTemplate) Handlers() []eventHandler {
	var handlers []eventHandler
	v := visitor.New()
	walkElement := v.Element
	v.Element = func(e *parser.Element) error {
		handlers = append(handlers, parseEventHandlers(&e.Attributes, t.scope)...)
		return walkElement(e)
	}
	_ = t.src.Node.Visit(v)
	return handlers
}

// LookupHandlerMethod looks up a method's signature in the package scan. It resolves the
// selector's first name in the scope, then follows its fields to find the receiver's type.
func (t liveTemplate) LookupHandlerMethod(method string) (gosrc.Signature, bool) {
	// TODO: Support methods in other packages.
	sel, err := gosrc.ParseSelector(method)
	if err != nil || sel.Ptr {
		return gosrc.Signature{}, false
	}
	// TODO: Symbol tables for nested scopes would support the receiver being a local variable
	// that aliases a state parameter field.
	root, ok := t.scope.lookup(sel.Path[0])
	if !ok {
		return gosrc.Signature{}, false
	}
	ref, ok := t.pkg.TypeAt(root.typ, sel.Path[1:]...)
	if !ok {
		return gosrc.Signature{}, false
	}
	typ, found := t.pkg.Type(ref)
	if !found {
		return gosrc.Signature{}, false
	}
	return typ.Method(sel.Sel)
}

// insertDeclarations puts the declarations of the template's contexts at the template's top.
func (t liveTemplate) insertDeclarations() {
	own := t.LvParam()
	var nodes []parser.Node
	for _, ctx := range t.scope.declared() {
		nodes = append(nodes, goCode(contextDeclaration(ctx, own), t.src.Node.Expression.Range))
	}
	t.src.Node.Children = slices.Insert(t.src.Node.Children, 0, nodes...)
}

// goCode returns a code node with the text, on a line of its own.
func goCode(text string, at parser.Range) *parser.GoCode {
	return &parser.GoCode{Expression: parser.Expression{Value: text, Range: at}, TrailingSpace: parser.SpaceVertical}
}
