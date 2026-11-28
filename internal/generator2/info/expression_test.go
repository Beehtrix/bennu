package info_test

import (
	"slices"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

// firstTextExpression returns the first expression in the nodes. It fails
// the test when the nodes hold none. Example:
//
//	<p>{ c.Count }</p>
func firstTextExpression(t *testing.T, nodes []parser.Node) *parser.Expression {
	t.Helper()
	found := findTextExpression(nodes)
	if found == nil {
		t.Fatal("the template has no text expression")
	}
	return found
}

// findTextExpression returns the first expression in the nodes, and nil
// when they hold none.
func findTextExpression(nodes []parser.Node) *parser.Expression {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.StringExpression:
			return &n.Expression
		case *parser.Element:
			if e := findTextExpression(n.Children); e != nil {
				return e
			}
		}
	}
	return nil
}

func TestPackage_LookupExpression(t *testing.T) {
	const state = "package page\n\ntype Counter struct {\n\tCount int\n\tName  string\n\tNext  *Counter\n}\n"
	live := func(imports, body string) string {
		return "package page\n\nimport (\n\t\"github.com/bilus/bennu\"\n" + imports + ")\n\ntempl page(lv bennu.Ctx, c *Counter) {\n\t" + body + "\n}\n"
	}
	cases := []struct {
		name    string
		templ   string
		typ     string
		imports []string // each as "name path", with an empty name for the package's own
	}{
		{
			name:  "a field of the state",
			templ: live("", "<p>{ c.Count }</p>"),
			typ:   "int",
		},
		{
			name:  "an expression inside nested elements",
			templ: live("", "<div><p>{ c.Name }</p></div>"),
			typ:   "string",
		},
		{
			name:  "a pointer to a type of the package",
			templ: live("", "<p>{ c.Next }</p>"),
			typ:   "*Counter",
		},
		{
			name:    "a call of a function of an imported package",
			templ:   live("\t\"strings\"\n", "<p>{ strings.ToUpper(c.Name) }</p>"),
			typ:     "string",
			imports: []string{" strings"},
		},
		{
			name:    "an import under another name",
			templ:   live("\tstr \"strings\"\n", "<p>{ str.ToUpper(c.Name) }</p>"),
			typ:     "string",
			imports: []string{"str strings"},
		},
		{
			name:    "a type of an imported package",
			templ:   live("\t\"time\"\n", "<p>{ time.Duration(c.Count) }</p>"),
			typ:     "time.Duration",
			imports: []string{" time"},
		},
		{
			name:  "an expression of a plain template",
			templ: "package page\n\ntempl view(c *Counter) {\n\t<p>{ c.Count }</p>\n}\n",
			typ:   "int",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": c.templ})
			e := firstTextExpression(t, firstTemplate(t, p).Children)
			got, ok := p.LookupExpression(e)
			if !ok {
				t.Fatal("the package does not know the expression")
			}
			if got.Type().String() != c.typ {
				t.Errorf("got the type %q, want %q", got.Type(), c.typ)
			}
			var imports []string
			for _, i := range got.Imports() {
				imports = append(imports, i.Name()+" "+i.Path())
			}
			if !slices.Equal(imports, c.imports) {
				t.Errorf("got the imports %q, want %q", imports, c.imports)
			}
		})
	}
}

func TestPackage_LookupExpression_Unknown(t *testing.T) {
	p := firstPackage(t, map[string]string{
		"state.go":   "package page\n\ntype Counter struct{ Title string }\n",
		"page.templ": "package page\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Counter) {\n\t<p>Hi</p>\n}\n",
	})
	if _, ok := p.LookupExpression(&parser.Expression{Value: "c.Count"}); ok {
		t.Error("the package knows an expression of no loaded file")
	}
}

func TestPackage_LookupExpression_ListAttribute(t *testing.T) {
	const state = "package page\n\ntype Counter struct{ Name string }\n"
	cases := []struct {
		name string
		attr string
	}{
		{name: "a list of classes", attr: `class={ "card", strings.ToLower(c.Name) }`},
		{name: "a list of styles", attr: `style={ "color:red", strings.ToLower(c.Name) }`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": "package page\n\nimport \"strings\"\n\ntempl view(c *Counter) {\n\t<p " + c.attr + ">x</p>\n}\n",
			})
			attr := firstExpressionAttribute(t, firstTemplate(t, p).Children)
			got, ok := p.LookupExpression(&attr.Expression)
			if !ok {
				t.Fatal("the package does not know the attribute's expression")
			}
			if got.Type().String() != "" {
				t.Errorf("got the type %q, want none for a list", got.Type())
			}
			var imports []string
			for _, i := range got.Imports() {
				imports = append(imports, i.Name()+" "+i.Path())
			}
			if want := []string{" strings"}; !slices.Equal(imports, want) {
				t.Errorf("got the imports %q, want %q", imports, want)
			}
		})
	}
}

func TestPackage_LookupExpression_AttributeValue(t *testing.T) {
	const state = "package page\n\ntype Counter struct{ Name string }\n"
	p := firstPackage(t, map[string]string{
		"state.go":   state,
		"page.templ": "package page\n\nimport (\n\t\"strings\"\n\n\t\"github.com/bilus/bennu\"\n)\n\ntempl page(lv bennu.Ctx, c *Counter) {\n\t<p title={ strings.ToUpper(c.Name) }>x</p>\n}\n",
	})
	attr := firstExpressionAttribute(t, firstTemplate(t, p).Children)
	got, ok := p.LookupExpression(&attr.Expression)
	if !ok {
		t.Fatal("the package does not know the attribute's expression")
	}
	if got.Type().String() != "string" {
		t.Errorf("got the type %q, want string", got.Type())
	}
	var imports []string
	for _, i := range got.Imports() {
		imports = append(imports, i.Name()+" "+i.Path())
	}
	if want := []string{" strings"}; !slices.Equal(imports, want) {
		t.Errorf("got the imports %q, want %q", imports, want)
	}
}
