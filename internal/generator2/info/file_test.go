package info_test

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTemplFile_Path(t *testing.T) {
	p := firstPackage(t, hello)
	want := filepath.Join(p.Dir(), "page.templ")
	if got := p.Files()[0].Path(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTemplFile_Imports(t *testing.T) {
	p := firstPackage(t, map[string]string{
		"page.templ": "package page\n\nimport (\n\tb \"github.com/bilus/bennu\"\n\t\"strings\"\n)\n\ntempl page(lv b.Ctx) {\n\t<p>{ strings.ToUpper(\"x\") }</p>\n}\n",
	})
	var got []string
	for _, i := range p.Files()[0].Imports() {
		got = append(got, i.Name()+" "+i.Path())
	}
	if want := []string{"b github.com/bilus/bennu", " strings"}; !slices.Equal(got, want) {
		t.Errorf("got the imports %q, want %q", got, want)
	}
}
