package info_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

func TestModule_Packages(t *testing.T) {
	source := "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := info.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m.Packages()[0] = nil
	if m.Packages()[0] == nil {
		t.Error("a change of the returned packages reached the module")
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	source := "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n"
	for _, name := range []string{"page.templ", "sub/a.templ", "sub/b.templ", "sub/deep/c.templ", "plain/main.go"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
