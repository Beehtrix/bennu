package info_test

import (
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// firstTemplateCall returns the first call among the nodes and the elements below
// them.
func firstTemplateCall(nodes []parser.Node) *parser.TemplElementExpression {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.TemplElementExpression:
			return n
		case *parser.Element:
			if c := firstTemplateCall(n.Children); c != nil {
				return c
			}
		}
	}
	return nil
}

func TestPackage_TemplateCall(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = "package page\n\nimport \"github.com/a-h/templ\"\n\ntype Cell struct{ Count int }\n\ntype Board struct{ Left Cell }\n\nfunc (b *Board) View() templ.Component { return nil }\n\nfunc other() templ.Component { return nil }\n"
		cell  = "templ cellPanel(lv bennu.Ctx, c *Cell) {\n\t<span>{ c.Count }</span>\n}\n\n"
		plain = "templ badge() {\n\t<b>new</b>\n}\n\n"
	)
	cases := []struct {
		name   string
		templ  string // page.templ after its package clause and the import of bennu
		ok     bool
		callee string
		live   bool
	}{
		{
			name:   "a live template called from a live template",
			templ:  cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, &b.Left)\n}\n",
			ok:     true,
			callee: "cellPanel",
			live:   true,
		},
		{
			name:   "a call inside an element",
			templ:  cell + "templ page(lv bennu.Ctx, b *Board) {\n\t<div><p>\n\t\t@cellPanel(lv, &b.Left)\n\t</p></div>\n}\n",
			ok:     true,
			callee: "cellPanel",
			live:   true,
		},
		{
			name:   "a plain template called from a live template",
			templ:  plain + "templ page(lv bennu.Ctx, b *Board) {\n\t@badge()\n}\n",
			ok:     true,
			callee: "badge",
		},
		{
			name:   "a live template called from a plain template",
			templ:  cell + "templ page(b *Board) {\n\t@cellPanel(bennu.Ctx{}, &b.Left)\n}\n",
			ok:     true,
			callee: "cellPanel",
			live:   true,
		},
		{
			name:  "a function that is no template",
			templ: "templ page(lv bennu.Ctx, b *Board) {\n\t@other()\n}\n",
		},
		{
			name:  "a call by another form than a plain name",
			templ: "templ page(lv bennu.Ctx, b *Board) {\n\t@b.View()\n}\n",
		},
		{
			name:   "a call in the second live template of a file",
			templ:  cell + "templ page(lv bennu.Ctx, b *Board) {\n\t<p>x</p>\n}\n\ntempl outer(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, &b.Left)\n}\n",
			ok:     true,
			callee: "cellPanel",
			live:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			var call *parser.TemplElementExpression
			for _, n := range p.Files()[0].Tree().Nodes {
				if tmpl, ok := n.(*parser.HTMLTemplate); ok && call == nil {
					call = firstTemplateCall(tmpl.Children)
				}
			}
			if call == nil {
				t.Fatal("the file has no call")
			}
			got, ok := p.TemplateCall(call)
			if ok != c.ok {
				t.Fatalf("got ok %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if name, live := got.Callee().Signature().Name(), got.Callee().IsLive(); name != c.callee || live != c.live {
				t.Fatalf("got the callee %q, live %v; want %q, live %v", name, live, c.callee, c.live)
			}
		})
	}
}
