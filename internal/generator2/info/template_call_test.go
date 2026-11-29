package info_test

import (
	"slices"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/gentest"
)

// firstTemplateCall returns the first call in the templates of the package's first file.
func firstTemplateCall(t *testing.T, p *info.Package) *parser.TemplElementExpression {
	t.Helper()
	for _, n := range p.Files()[0].Tree().Nodes {
		if tmpl, ok := n.(*parser.HTMLTemplate); ok {
			if call := findTemplateCall(tmpl.Children); call != nil {
				return call
			}
		}
	}
	t.Fatal("the file has no call")
	return nil
}

// findTemplateCall returns the first call among the nodes and the elements below
// them, or nil.
func findTemplateCall(nodes []parser.Node) *parser.TemplElementExpression {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.TemplElementExpression:
			return n
		case *parser.Element:
			if c := findTemplateCall(n.Children); c != nil {
				return c
			}
		}
	}
	return nil
}

func TestPackage_LookupTemplateCall(t *testing.T) {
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
			live:   false,
		},
		{
			name:   "a live template called from a plain template",
			templ:  cell + "templ page(b *Board) {\n\t@cellPanel(bennu.Ctx{}, &b.Left)\n}\n",
			ok:     true,
			callee: "cellPanel",
			live:   true,
		},
		{
			name:   "a function that is no template",
			templ:  "templ page(lv bennu.Ctx, b *Board) {\n\t@other()\n}\n",
			ok:     false,
			callee: "",
			live:   false,
		},
		{
			name:   "a function with the name of a template that has a receiver",
			templ:  "templ (b *Board) other(lv bennu.Ctx) {\n\t<p>x</p>\n}\n\ntempl page(lv bennu.Ctx, b *Board) {\n\t@other()\n}\n",
			ok:     false,
			callee: "",
			live:   false,
		},
		{
			name:   "a call by another form than a plain name",
			templ:  "templ page(lv bennu.Ctx, b *Board) {\n\t@b.View()\n}\n",
			ok:     false,
			callee: "",
			live:   false,
		},
		{
			name:   "a parameter with the name of a template",
			templ:  cell + "templ page(lv bennu.Ctx, b *Board, cellPanel func(bennu.Ctx, *Cell) templ.Component) {\n\t@cellPanel(lv, &b.Left)\n}\n",
			ok:     false,
			callee: "",
			live:   false,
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
			call := firstTemplateCall(t, p)
			got, ok := p.LookupTemplateCall(call)
			if ok != c.ok {
				t.Fatalf("got ok %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if name, live := got.Callee().Decl().Name(), got.Callee().IsLive(); name != c.callee || live != c.live {
				t.Fatalf("got the callee %q, live %v; want %q, live %v", name, live, c.callee, c.live)
			}
		})
	}
}

func TestPackage_LookupTemplateCall_OtherPackage(t *testing.T) {
	dir := gentest.WriteModule(t, "info.test", map[string]string{
		"ui/card.templ": "package ui\n\nimport \"github.com/bilus/bennu\"\n\ntempl Card(lv bennu.Ctx) {\n\t<p>card</p>\n}\n",
		"page.templ":    "package page\n\nimport (\n\t\"github.com/bilus/bennu\"\n\n\t\"info.test/ui\"\n)\n\ntempl page(lv bennu.Ctx) {\n\t@ui.Card(lv)\n}\n",
	})
	m, err := info.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(m.Packages(), func(p *info.Package) bool { return p.Dir() == dir })
	if i < 0 {
		t.Fatalf("the module has no package in %s", dir)
	}
	p := m.Packages()[i]
	if got, ok := p.LookupTemplateCall(firstTemplateCall(t, p)); ok {
		t.Errorf("got a call of %s, want none for a template of another package", got.Callee().Decl().Name())
	}
}

func TestTemplateCall_Path(t *testing.T) {
	const (
		head  = "package page\n\nimport \"github.com/bilus/bennu\"\n\n"
		state = "package page\n\ntype Cell struct{ Count int }\n\ntype Board struct {\n\tLeft  Cell\n\tInner struct{ Cell Cell }\n\tCh    chan *Cell\n}\n\nvar shared Board\n"
		cell  = "templ cellPanel(lv bennu.Ctx, c *Cell) {\n\t<span>{ c.Count }</span>\n}\n\n"
		plain = "templ badge() {\n\t<b>new</b>\n}\n\n"
	)
	cases := []struct {
		name  string
		templ string // page.templ after its package clause and the import of bennu
		field string // the path's one field; empty for a call that names no field of the caller's state
	}{
		{
			name:  "the address of a field of the caller's state",
			templ: cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, &b.Left)\n}\n",
			field: "Left",
		},
		{
			name:  "other names for the Ctx and the state",
			templ: cell + "templ page(view bennu.Ctx, board *Board) {\n\t@cellPanel(view, &board.Left)\n}\n",
			field: "Left",
		},
		{
			name:  "the caller's own state",
			templ: cell + "templ page(lv bennu.Ctx, c *Cell) {\n\t@cellPanel(lv, c)\n}\n",
			field: "",
		},
		{
			name:  "a field of a field",
			templ: cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, &b.Inner.Cell)\n}\n",
			field: "",
		},
		{
			name:  "a field of a variable that is not the caller's state",
			templ: cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, &shared.Left)\n}\n",
			field: "",
		},
		{
			name:  "a state argument behind another operator than &",
			templ: cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv, <-b.Ch)\n}\n",
			field: "",
		},
		{
			name:  "another Ctx than the caller's own",
			templ: cell + "templ page(lv bennu.Ctx, b *Board, other bennu.Ctx) {\n\t@cellPanel(other, &b.Left)\n}\n",
			field: "",
		},
		{
			name:  "a Ctx argument that is not the caller's Ctx alone",
			templ: cell + "templ page(lv bennu.Ctx, b *Board) {\n\t@cellPanel(lv.WithField(\"x\"), &b.Left)\n}\n",
			field: "",
		},
		{
			name:  "a plain template",
			templ: plain + "templ page(lv bennu.Ctx, b *Board) {\n\t@badge()\n}\n",
			field: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": head + c.templ})
			node := firstTemplateCall(t, p)
			call, ok := p.LookupTemplateCall(node)
			if !ok {
				t.Fatal("the package does not know the call")
			}
			path, ok := call.Path()
			if ok != (c.field != "") {
				t.Fatalf("got a path: %v, want: %v", ok, c.field != "")
			}
			if !ok {
				return
			}
			if names := fieldNames(t, path); !slices.Equal(names, []string{c.field}) {
				t.Fatalf("got the steps %v, want the field %s", names, c.field)
			}
			if id, hasID := path.ID(); !hasID || id.String() != c.field {
				t.Fatalf("got the id %q, %v; want %q", id.String(), hasID, c.field)
			}
		})
	}
}
