package typecheck_test

import (
	"go/types"
	"path/filepath"
	"slices"
	"testing"

	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/info/internal/typecheck"
	"github.com/bilus/bennu/internal/generator2/internal/generr"
	"github.com/bilus/bennu/internal/gentest"
)

func TestDeclarations_LookupFunctionDecl(t *testing.T) {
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
			want:  nil,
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
			decls, _, trees := runTypeCheck(t, c.files)
			if err := decls.Err(); err != nil {
				t.Fatalf("the check reports %v", err)
			}
			sig, ok := decls.LookupFunctionDecl(findTemplate(t, trees[c.file], c.tmpl))
			if !ok {
				t.Fatal("the declarations hold no declaration for a checked template")
			}
			if !sig.IsTempl {
				t.Error("the declaration of a template is not marked as one")
			}
			var got []string
			for _, p := range sig.Params {
				got = append(got, types.Unalias(p.Type.Type).String())
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got the parameter types %v, want %v", got, c.want)
			}
		})
	}
}

func TestDeclarations_LookupFunctionDecl_TemplateOfOtherDeclarations(t *testing.T) {
	files := map[string]string{"page.templ": "package main\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"}
	decls, _, _ := runTypeCheck(t, files)
	_, _, others := runTypeCheck(t, files)
	if _, ok := decls.LookupFunctionDecl(findTemplate(t, others["page.templ"], "hello")); ok {
		t.Error("the declarations hold a template of other declarations")
	}
}

func TestDeclarations_Err(t *testing.T) {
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
			want: "",
		},
		{
			name:  "an import that the signatures leave out",
			files: map[string]string{"page.templ": head + "import \"time\"\n\ntempl page()" + body},
			want:  "",
		},
		{
			name:  "an import with a name that the signatures leave out",
			files: map[string]string{"page.templ": head + "import str \"strings\"\n\ntempl page()" + body},
			want:  "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			decls, dir, _ := runTypeCheck(t, c.files)
			got := ""
			if err := decls.Err(); err != nil {
				got = generr.RelativePaths(dir, err).Error()
			}
			if got != c.want {
				t.Errorf("got the error\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestParseDeclarations_NoSource(t *testing.T) {
	decls, err := typecheck.ParseDeclarations(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := decls.Err(); err != nil {
		t.Errorf("got the error %v, want none", err)
	}
	defs, err := decls.ParseDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	if err := defs.Err(); err != nil {
		t.Errorf("got the definitions' error %v, want none", err)
	}
}

func TestParseDeclarations_RelativePath(t *testing.T) {
	const templ = "package page\n\ntempl page() {\n\t<p>x</p>\n}\n"
	dir := gentest.WriteModule(t, "typecheck.test", map[string]string{"page.templ": templ})
	abs := func(name string) string { return filepath.Join(dir, name) }
	tree, err := parser.Parse(abs("page.templ"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		source typecheck.Source
		path   string // the relative one among the source's paths
	}{
		{
			name:   "the templ file",
			source: typecheck.Source{Path: "page.templ", Tree: tree, TemplGoPath: abs("page_templ.go"), ComponentPath: abs("page_live.go")},
			path:   "page.templ",
		},
		{
			name:   "templ's Go file",
			source: typecheck.Source{Path: abs("page.templ"), Tree: tree, TemplGoPath: "page_templ.go", ComponentPath: abs("page_live.go")},
			path:   "page_templ.go",
		},
		{
			name:   "the component file",
			source: typecheck.Source{Path: abs("page.templ"), Tree: tree, TemplGoPath: abs("page_templ.go"), ComponentPath: "page_live.go"},
			path:   "page_live.go",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := "internal error: the path " + c.path + " is not absolute"
			decls, err := typecheck.ParseDeclarations([]typecheck.Source{c.source})
			if err == nil {
				t.Fatalf("got no error, want %q", want)
			}
			if decls != nil || err.Error() != want {
				t.Errorf("got the declarations %v and the error %q; want none and %q", decls, err, want)
			}
		})
	}
}

func TestSource_Imports(t *testing.T) {
	const templ = `package page

import "strings"

import (
	b "github.com/bilus/bennu"
	. "fmt"
	_ "embed"
)

var title = strings.ToUpper("hi")

templ page(lv b.Ctx) {
	<p>x</p>
}
`
	tree, err := parser.ParseString(templ)
	if err != nil {
		t.Fatal(err)
	}
	got := typecheck.Source{Path: "page.templ", Tree: tree, TemplGoPath: "", ComponentPath: ""}.Imports()
	want := []typecheck.Import{
		{Path: "strings", Name: ""},
		{Name: "b", Path: "github.com/bilus/bennu"},
		{Name: ".", Path: "fmt"},
		{Name: "_", Path: "embed"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got the imports %+v, want %+v", got, want)
	}
	var zero typecheck.Source
	if got := zero.Imports(); got != nil {
		t.Errorf("a zero Source has the imports %+v, want none", got)
	}
}
