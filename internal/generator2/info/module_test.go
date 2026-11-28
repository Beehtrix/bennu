package info_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
	"github.com/bilus/bennu/internal/gentest"
)

func TestModule_Packages(t *testing.T) {
	m, err := info.Load(gentest.WriteModule(t, "info.test", hello))
	if err != nil {
		t.Fatal(err)
	}
	m.Packages()[0] = nil
	if m.Packages()[0] == nil {
		t.Error("a change of the returned packages reached the module")
	}
}

func TestLoad(t *testing.T) {
	templ := func(pkg string) string { return "package " + pkg + "\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n" }
	dir := gentest.WriteModule(t, "info.test", map[string]string{
		"page.templ":       templ("page"),
		"sub/a.templ":      templ("sub"),
		"sub/b.templ":      "package sub\n\ntempl other() {\n\t<h1>Hi</h1>\n}\n",
		"sub/deep/c.templ": templ("deep"),
		"plain/main.go":    "package plain\n",
	})
	m, err := info.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range m.Packages() {
		for _, f := range p.Files() {
			rel, err := filepath.Rel(dir, f.Path())
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Dir(f.Path()) != p.Dir() {
				t.Errorf("%s stands in the package of %s", f.Path(), p.Dir())
			}
			got = append(got, filepath.ToSlash(rel))
		}
	}
	want := []string{"page.templ", "sub/a.templ", "sub/b.templ", "sub/deep/c.templ"}
	if !slices.Equal(got, want) {
		t.Errorf("got the files %v, want %v", got, want)
	}
	if n := len(m.Packages()); n != 3 {
		t.Errorf("got %d packages, want 3", n)
	}
}

func TestLoad_CompileError(t *testing.T) {
	dir := gentest.WriteModule(t, "info.test", map[string]string{
		"page.templ": "package page\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Missing) {\n\t<h1>Hi</h1>\n}\n",
	})
	m, err := info.Load(dir)
	if err == nil {
		t.Fatal("got no error for an undefined type")
	}
	if m != nil {
		t.Error("got a module beside the error")
	}
	for _, part := range []string{filepath.Join(dir, "page.templ") + ":5", "undefined: Missing"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("the error %q lacks %q", err, part)
		}
	}
}

func TestLoad_PointerToCtx(t *testing.T) {
	const bennu = "import \"github.com/bilus/bennu\"\n\n"
	cases := []struct {
		name  string
		templ string // page.templ after its package clause
		state string // state.go after its package clause, when not empty
		want  string // the error after the templ file's path
	}{
		{
			name:  "a pointer to the Ctx",
			templ: bennu + "templ page(lv *bennu.Ctx) {\n\t<h1>Hi</h1>\n}\n",
			want:  ":5:7: the first parameter of the template page is a pointer to the Ctx (*bennu.Ctx); use bennu.Ctx",
			state: "",
		},
		{
			name:  "a pointer to an alias of the Ctx",
			templ: "templ page(lv *Ctx) {\n\t<h1>Hi</h1>\n}\n",
			state: bennu + "type Ctx = bennu.Ctx\n",
			want:  ":3:7: the first parameter of the template page is a pointer to the Ctx (*Ctx); use Ctx",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"page.templ": "package page\n\n" + c.templ}
			if c.state != "" {
				files["state.go"] = "package page\n\n" + c.state
			}
			dir := gentest.WriteModule(t, "info.test", files)
			m, err := info.Load(dir)
			if m != nil {
				t.Error("got a module beside the error")
			}
			want := filepath.Join(dir, "page.templ") + c.want
			if err == nil || err.Error() != want {
				t.Errorf("got the error %v, want %s", err, want)
			}
		})
	}
}

func TestLoad_RelativeDir(t *testing.T) {
	dir := gentest.WriteModule(t, "info.test", map[string]string{
		"ui/page.templ": "package ui\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx) {\n\t<h1>Hi</h1>\n}\n",
	})
	t.Chdir(dir)
	m, err := info.Load("ui")
	if err != nil {
		t.Fatal(err)
	}
	p := m.Packages()[0]
	tmpl, ok := p.LookupTemplate(firstTemplate(t, p))
	if !ok || !tmpl.IsLive() {
		t.Errorf("got a template %v, live %v; want a live one", ok, tmpl.IsLive())
	}
	if want := filepath.Join(dir, "ui", "page.templ"); p.Files()[0].Path() != want {
		t.Errorf("got the path %s, want the absolute path %s", p.Files()[0].Path(), want)
	}
}
