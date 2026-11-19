package info_test

import (
	"path/filepath"
	"testing"
)

func TestFile_Path(t *testing.T) {
	p := firstPackage(t, "package page\n\ntempl hello() {\n\t<h1>Hi</h1>\n}\n")
	want := filepath.Join(p.Dir(), "page.templ")
	if got := p.Files()[0].Path(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
