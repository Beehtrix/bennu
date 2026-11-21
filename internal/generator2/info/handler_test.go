package info_test

import (
	"slices"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// firstExpressionAttribute returns the first attribute with an expression
// among the nodes and the elements below them.
func firstExpressionAttribute(nodes []parser.Node) *parser.ExpressionAttribute {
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
		if ea := firstExpressionAttribute(el.Children); ea != nil {
			return ea
		}
	}
	return nil
}

func TestPackage_LookupHandler(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = head + "type Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) { c.Count++ }\n"
	)
	cases := []struct {
		name     string
		templ    string // page.templ after its package clause and the import of bennu
		ok       bool
		receiver string
		method   string
		ctx      string
	}{
		{
			name:     "a method of the state on a button",
			templ:    "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
			ok:       true,
			receiver: "c *Counter",
			method:   "Inc",
			ctx:      "lv bennu.Ctx",
		},
		{
			name:     "a handler on an element below another",
			templ:    "templ page(view bennu.Ctx, s *Counter) {\n\t<div><button phx-click={ s.Inc }>+</button></div>\n}\n",
			ok:       true,
			receiver: "s *Counter",
			method:   "Inc",
			ctx:      "view bennu.Ctx",
		},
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
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ lv.Inc }>+</button>\n}\n",
		},
		{
			name:  "a call in place of a method",
			templ: "templ page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ c.Inc(lv) }>+</button>\n}\n",
		},
		{
			name:  "a plain template",
			templ: "templ page(c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			attr := firstExpressionAttribute(firstTemplate(t, p).Children)
			if attr == nil {
				t.Fatal("the template has no attribute with an expression")
			}
			written := attr.Expression.Value
			h, ok := p.LookupHandler(attr)
			if ok != c.ok {
				t.Fatalf("got a handler: %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if h.Receiver().String() != c.receiver || h.Method() != c.method || h.Ctx().String() != c.ctx {
				t.Errorf("got the receiver %q, the method %q and the Ctx %q; want %q, %q and %q",
					h.Receiver(), h.Method(), h.Ctx(), c.receiver, c.method, c.ctx)
			}
			attr.Expression.Value = "changed"
			if again, ok := p.LookupHandler(attr); !ok || again.Method() != c.method {
				t.Errorf("after a change of the attribute's text %q the handler is %v, %q; want the same handler", written, ok, again.Method())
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
		},
		{
			name:  "a plain template",
			templ: "templ page(c *Counter) {\n\t<button phx-click={ c.Inc }>+</button>\n}\n",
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
