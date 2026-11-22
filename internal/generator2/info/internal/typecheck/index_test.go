package typecheck_test

import (
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
)

func TestIndex_LookupFunctionDecl(t *testing.T) {
	const bennuImport = "import \"github.com/bilus/bennu\"\n\n"
	// bennu.Ctx is itself an alias of this type.
	const runtimeCtx = "github.com/bilus/bennu/internal/livectx.Ctx"
	cases := []struct {
		name  string
		files map[string]string
		file  string
		tmpl  string
		want  []string // each parameter's type, with any alias resolved
	}{
		{
			name:  "no parameter",
			files: map[string]string{"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"},
			file:  "page.templ",
			tmpl:  "hello",
		},
		{
			name:  "a parameter of a basic type",
			files: map[string]string{"page.templ": "package main\n\ntempl hello(name string) {\n\t<h1>Hi</h1>\n}\n"},
			file:  "page.templ",
			tmpl:  "hello",
			want:  []string{"string"},
		},
		{
			name: "the Ctx and a type of the package",
			files: map[string]string{
				"state.go":   "package main\n\ntype Counter struct{ N int }\n",
				"page.templ": "package main\n\n" + bennuImport + "templ page(lv bennu.Ctx, c *Counter) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "page",
			want: []string{runtimeCtx, "*typecheck.test.Counter"},
		},
		{
			name: "an alias of the Ctx",
			files: map[string]string{
				"state.go":   "package main\n\n" + bennuImport + "type Ctx = bennu.Ctx\n",
				"page.templ": "package main\n\ntempl page(lv Ctx) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "page",
			want: []string{runtimeCtx},
		},
		{
			name: "a type of an imported package",
			files: map[string]string{
				"page.templ": "package main\n\nimport \"time\"\n\ntempl hello(at time.Time) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "hello",
			want: []string{"time.Time"},
		},
		{
			name: "the second template of a file",
			files: map[string]string{
				"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n\ntempl other(n int) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "page.templ",
			tmpl: "other",
			want: []string{"int"},
		},
		{
			name: "a template of a package below",
			files: map[string]string{
				"page.templ":    "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n",
				"ui/state.go":   "package ui\n\ntype Card struct{ Title string }\n",
				"ui/card.templ": "package ui\n\ntempl View(c Card) {\n\t<h1>Hi</h1>\n}\n",
			},
			file: "ui/card.templ",
			tmpl: "View",
			want: []string{"typecheck.test/ui.Card"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			index, _, trees := check(t, c.files)
			if err := index.Err(); err != nil {
				t.Fatalf("the check reports %v", err)
			}
			sig, ok := index.LookupFunctionDecl(template(t, trees[c.file], c.tmpl))
			if !ok {
				t.Fatal("the index has no declaration for a checked template")
			}
			if !sig.IsTempl {
				t.Error("the declaration of a template is not marked as one")
			}
			var got []string
			for _, p := range sig.Params {
				got = append(got, types.Unalias(p.Type).String())
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got the parameter types %v, want %v", got, c.want)
			}
		})
	}
}

func TestIndex_LookupFunctionDecl_TemplateOfAnotherIndex(t *testing.T) {
	files := map[string]string{"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"}
	index, _, _ := check(t, files)
	_, _, others := check(t, files)
	if _, ok := index.LookupFunctionDecl(template(t, others["page.templ"], "hello")); ok {
		t.Error("the index has a signature for a template of another index")
	}
}

func TestIndex_Err(t *testing.T) {
	const (
		head = "package main\n\n"
		body = " {\n\t<h1>Hi</h1>\n}\n"
	)
	cases := []struct {
		name  string
		files map[string]string
		want  string // the error with each path relative to the module, or "" for none
	}{
		{
			name:  "an undefined type in a signature",
			files: map[string]string{"page.templ": head + "import \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Missing)" + body},
			want:  "page.templ:5:29: undefined: Missing",
		},
		{
			name:  "a template declared twice keeps the compiler's order",
			files: map[string]string{"page.templ": head + "templ a()" + body + "\ntempl a()" + body},
			want:  "page.templ:7:7: a redeclared in this block\npage.templ:3:7: \tother declaration of a",
		},
		{
			name: "a redeclaration of a Go file's function",
			files: map[string]string{
				"page.templ": head + "templ page()" + body,
				"page.go":    head + "func page() {}\n",
			},
			want: "page.templ:3:7: page redeclared in this block\npage.go:3:6: \tother declaration of page",
		},
		{
			name: "a Go file's redeclaration of a template",
			files: map[string]string{
				"a.templ": head + "templ first()" + body,
				"z.go":    head + "func first() {}\n",
			},
			want: "z.go:3:6: first redeclared in this block\na.templ:3:7: \tother declaration of first",
		},
		{
			name:  "a syntax error in a signature",
			files: map[string]string{"page.templ": head + "templ hello(a int,, b)" + body},
			want:  "page.templ:3:19: expected ')', found ','\npage.templ:3:22: missing parameter type",
		},
		{
			name:  "a syntax error in the file's Go code",
			files: map[string]string{"page.templ": head + "func broken( {\n\ntempl hello()" + body},
			want:  "page.templ:3:14: expected ')', found '{'",
		},
		{
			name: "an error of a Go file alone",
			files: map[string]string{
				"page.templ": head + "templ page()" + body,
				"main.go":    head + "func main() { _ = pageTree }\n",
			},
		},
		{
			name:  "an import that the signatures leave out",
			files: map[string]string{"page.templ": head + "import \"time\"\n\ntempl page()" + body},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			index, dir, _ := check(t, c.files)
			got := ""
			if err := index.Err(); err != nil {
				got = strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
			}
			if got != c.want {
				t.Errorf("got the error\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestBuildIndex_NoSource(t *testing.T) {
	index, err := typecheck.BuildIndex(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Err(); err != nil {
		t.Errorf("got the error %v, want none", err)
	}
}
