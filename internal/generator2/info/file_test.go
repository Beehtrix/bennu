package info_test

import (
	"path/filepath"
	"testing"
)

func TestTemplFile_Path(t *testing.T) {
	p := firstPackage(t, hello)
	want := filepath.Join(p.Dir(), "page.templ")
	if got := p.Files()[0].Path(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
