package typecheck_test

import (
	"path/filepath"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
)

func TestDefinitions_LookupExpression(t *testing.T) {
	decls, _, trees := runTypeCheck(t, map[string]string{
		"state.go":   "package main\n\ntype Counter struct{ Count int }\n",
		"page.templ": "package main\n\ntempl page(c *Counter) {\n\t<p>{ c.Count }</p>\n}\n",
	})
	defs, err := decls.ParseDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	if err := defs.Err(); err != nil {
		t.Fatalf("the check reports %v", err)
	}
	var text *parser.StringExpression
	for _, n := range findTemplate(t, trees["page.templ"], "page").Children {
		if el, ok := n.(*parser.Element); ok {
			text = el.Children[0].(*parser.StringExpression)
		}
	}
	checked, ok := defs.LookupExpression(&text.Expression)
	if !ok {
		t.Fatal("the definitions hold no type for a text expression")
	}
	if checked.Type.Fragment != "int" {
		t.Errorf("got the type %s, want int", checked.Type.Fragment)
	}
}

func TestDefinitions_Err(t *testing.T) {
	const state = "package main\n\ntype Counter struct{ Count int }\n"
	cases := []struct {
		name  string
		templ string // page.templ after its package clause
		want  string // the error with each path relative to the module
	}{
		{
			name:  "an undefined field",
			templ: "templ page(c *Counter) {\n\t<p>{ c.Missing }</p>\n}\n",
			want:  "page.templ:4:9: c.Missing undefined (type *Counter has no field or method Missing)",
		},
		{
			name:  "two mistakes keep the order of the file",
			templ: "templ page(c *Counter) {\n\t<p>{ c.Missing }</p>\n\t<p>{ other }</p>\n}\n",
			want:  "page.templ:4:9: c.Missing undefined (type *Counter has no field or method Missing)\npage.templ:5:7: undefined: other",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			decls, dir, _ := runTypeCheck(t, map[string]string{"state.go": state, "page.templ": "package main\n\n" + c.templ})
			if err := decls.Err(); err != nil {
				t.Fatalf("the declarations report %v", err)
			}
			defs, err := decls.ParseDefinitions()
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if err := defs.Err(); err != nil {
				got = strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
			}
			if got != c.want {
				t.Errorf("got the error\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestDeclarations_ParseDefinitions_AfterACompileError(t *testing.T) {
	decls, _, _ := runTypeCheck(t, map[string]string{"page.templ": "package main\n\ntempl page(c *Missing) {\n\t<p>Hi</p>\n}\n"})
	if decls.Err() == nil {
		t.Fatal("the declarations report no error for an undefined type")
	}
	if _, err := decls.ParseDefinitions(); err == nil {
		t.Error("the definitions of declarations with a compile error give no error")
	}
}
