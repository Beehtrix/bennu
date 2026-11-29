package info_test

import (
	"slices"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

func TestFunctionDecl_Imports(t *testing.T) {
	const (
		runtime = "github.com/bilus/bennu"
		body    = " {\n\t<h1>Hi</h1>\n}\n"
	)
	cases := []struct {
		name  string
		templ string                 // page.templ after its package clause
		want  []info.ImportStatement // the statement of each reference
	}{
		{
			name:  "no parameter",
			templ: "templ hello()" + body,
			want:  nil,
		},
		{
			name:  "types without a package",
			templ: "templ hello(name string, n []int)" + body,
			want:  nil,
		},
		{
			name:  "an import used only outside of a signature",
			templ: "import \"time\"\n\nvar start time.Time\n\ntempl hello(name string)" + body,
			want:  nil,
		},
		{
			name:  "the runtime",
			templ: "import \"" + runtime + "\"\n\ntempl page(lv bennu.Ctx)" + body,
			want:  []info.ImportStatement{info.NewImportStatement("", runtime)},
		},
		{
			name:  "an import under another name",
			templ: "import b \"" + runtime + "\"\n\ntempl page(lv b.Ctx)" + body,
			want:  []info.ImportStatement{info.NewImportStatement("b", runtime)},
		},
		{
			name:  "a dot import",
			templ: "import . \"time\"\n\ntempl hello(at Time)" + body,
			want:  []info.ImportStatement{info.NewImportStatement(".", "time")},
		},
		{
			name:  "two packages in one parameter, sorted by path",
			templ: "import (\n\t\"time\"\n\t\"net/url\"\n)\n\ntempl hello(f func(url.Values) map[string][]time.Duration)" + body,
			want:  []info.ImportStatement{info.NewImportStatement("", "net/url"), info.NewImportStatement("", "time")},
		},
		{
			name:  "one package in two parameters",
			templ: "import \"time\"\n\ntempl hello(at time.Time, d time.Duration)" + body,
			want:  []info.ImportStatement{info.NewImportStatement("", "time")},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"page.templ": "package page\n\n" + c.templ})
			tmpl := lookupFirstTemplate(t, p)
			var got []info.ImportStatement
			for _, r := range tmpl.Decl().Imports() {
				got = append(got, r.Statement())
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got the imports %v, want %v", got, c.want)
			}
		})
	}
}

func TestImportStatement(t *testing.T) {
	i := info.NewImportStatement("b", "github.com/bilus/bennu")
	if i.Name() != "b" || i.Path() != "github.com/bilus/bennu" {
		t.Errorf("got the name %q and the path %q", i.Name(), i.Path())
	}
}
