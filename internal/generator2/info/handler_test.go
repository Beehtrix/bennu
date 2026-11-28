package info_test

import (
	"slices"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
)

// lookupHandlerAttribute returns an attribute that binds an event to a
// method. It fails the test for every other attribute.
func lookupHandlerAttribute(t *testing.T, p *info.Package, a *parser.ExpressionAttribute) info.HandlerAttribute {
	t.Helper()
	found, _ := p.LookupAttribute(a)
	handler, ok := found.(info.HandlerAttribute)
	if !ok {
		t.Fatalf("the attribute %s is %T, want a handler attribute", a.Key.String(), found)
	}
	return handler
}

// firstExpressionAttribute returns the first attribute with an expression
// among the nodes and the elements below them. It fails the test when the
// nodes hold none.
func firstExpressionAttribute(t *testing.T, nodes []parser.Node) *parser.ExpressionAttribute {
	t.Helper()
	found := findExpressionAttribute(nodes)
	if found == nil {
		t.Fatal("the template has no attribute with an expression")
	}
	return found
}

// findExpressionAttribute returns the first attribute with an expression
// among the nodes and the elements below them, and nil when they hold none.
func findExpressionAttribute(nodes []parser.Node) *parser.ExpressionAttribute {
	for _, n := range nodes {
		el, ok := n.(*parser.Element)
		if !ok {
			continue
		}
		for _, a := range el.Attributes {
			if ea, ok := a.(*parser.ExpressionAttribute); ok {
				return ea
			}
		}
		if ea := findExpressionAttribute(el.Children); ea != nil {
			return ea
		}
	}
	return nil
}

func TestHandlerAttribute(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = head + "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n\nfunc (c *Counter) Label() string { return \"inc\" }\n\nvar other = &Counter{}\n"
	)
	cases := []struct {
		name     string
		templ    string // page.templ after its package clause and the import of bennu
		receiver string
		method   string
		ctx      string
	}{
		{
			name:     "a method of the state on a button",
			templ:    "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
			receiver: "c *Counter",
			method:   "Inc",
			ctx:      "lv bennu.Ctx",
		},
		{
			name:     "a handler on an element below another",
			templ:    "templ page(view bennu.Ctx, s *Counter) {\n\t<div><button phx-click={ s.Inc }>+</button></div>\n}\n",
			receiver: "s *Counter",
			method:   "Inc",
			ctx:      "view bennu.Ctx",
		},
	}
	others := []struct {
		name  string
		templ string // page.templ after its package clause and the import of bennu
	}{
		{
			name:  "an attribute that is no phx- attribute",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button title={ c.Inc }>+</button>\n}\n",
		},
		{
			name:  "a name that is no parameter of the template",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ other.Inc }>+</button>\n}\n",
		},
		{
			name:  "a method of the Ctx itself",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ lv.ID }>+</button>\n}\n",
		},
		{
			name:  "a call in place of a method",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Label() }>+</button>\n}\n",
		},
		{
			name:  "a plain template",
			templ: "templ page(c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			attr := firstExpressionAttribute(t, firstTemplate(t, p).Children)
			written := attr.Expression.Value
			h := lookupHandlerAttribute(t, p, attr)
			if h.Receiver().String() != c.receiver || h.Method() != c.method || h.Ctx().String() != c.ctx {
				t.Errorf("got the receiver %q, the method %q and the Ctx %q; want %q, %q and %q",
					h.Receiver(), h.Method(), h.Ctx(), c.receiver, c.method, c.ctx)
			}
			attr.Expression.Value = "changed"
			if again := lookupHandlerAttribute(t, p, attr); again.Method() != c.method {
				t.Errorf("after a change of the attribute's text %q the handler is %q; want the same handler", written, again.Method())
			}
		})
	}
	for _, c := range others {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			attr := firstExpressionAttribute(t, firstTemplate(t, p).Children)
			found, _ := p.LookupAttribute(attr)
			if _, ok := found.(info.HandlerAttribute); ok {
				t.Fatalf("the attribute %s is a handler attribute, want another kind", attr.Key.String())
			}
		})
	}
}

func TestPackage_LookupHandlers(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = head + "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n\nfunc (c *Counter) Dec(lv bennu.Ctx) { c.Count-- }\n"
	)
	cases := []struct {
		name  string
		templ string   // page.templ after its package clause and the import of bennu
		want  []string // each handler's method, in the order of the markup
	}{
		{
			name:  "two handlers in the order of the markup",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<div>\n\t\t<button phx-click={ c.Dec }>-</button>\n\t\t<button phx-click={ c.Inc }>+</button>\n\t</div>\n}\n",
			want:  []string{"Dec", "Inc"},
		},
		{
			name:  "one method on two buttons",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
			want:  []string{"Inc", "Inc"},
		},
		{
			name:  "a template without a handler",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<p>Hi</p>\n}\n",
			want:  nil,
		},
		{
			name:  "a plain template",
			templ: "templ page(c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
			want:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			var got []string
			for _, h := range p.LookupHandlers(firstTemplate(t, p)) {
				got = append(got, h.Method())
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got the methods %v, want %v", got, c.want)
			}
		})
	}
}

func TestHandlerAttribute_Decl(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		templ = head + "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n"
	)
	cases := []struct {
		name     string
		state    string // state.go after its package clause and the import of bennu
		ok       bool
		receiver string
		params   []string // each parameter as Go writes it
	}{
		{
			name:     "a method of the pointer",
			state:    "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n",
			ok:       true,
			receiver: "c *Counter",
			params:   []string{"lv bennu.Ctx"},
		},
		{
			name:     "a method of the value, with a Ctx that has no name",
			state:    "type Counter struct{ Count int }\n\nfunc (Counter) Inc(bennu.Ctx) {}\n",
			ok:       true,
			receiver: "Counter",
			params:   []string{"bennu.Ctx"},
		},
		{
			name:     "a method of an embedded type",
			state:    "type Counter struct{ step }\n\ntype step struct{ Count int }\n\nfunc (s *step) Inc(lv bennu.Ctx) { s.Count++ }\n",
			ok:       true,
			receiver: "s *step",
			params:   []string{"lv bennu.Ctx"},
		},
		{
			name:     "a field of a function type",
			state:    "type Counter struct{ Inc func(bennu.Ctx) }\n",
			ok:       false,
			receiver: "",
			params:   nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": head + c.state, "page.templ": templ})
			h := lookupHandlerAttribute(t, p, firstExpressionAttribute(t, firstTemplate(t, p).Children))
			decl, ok := h.Decl()
			if ok != c.ok {
				t.Fatalf("got a declaration: %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if decl.Name() != "Inc" {
				t.Errorf("got the name %q, want Inc", decl.Name())
			}
			if r, ok := decl.Receiver(); !ok || r.String() != c.receiver {
				t.Errorf("got the receiver %q (%v), want %q", r, ok, c.receiver)
			}
			var got []string
			for _, param := range decl.Params() {
				got = append(got, param.String())
			}
			if !slices.Equal(got, c.params) {
				t.Errorf("got the parameters %v, want %v", got, c.params)
			}
		})
	}
}
