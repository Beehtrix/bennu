// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package templsrc_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/templsrc"
)

// writeFiles writes each file of the map into a fresh directory and returns it.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		src := "package p\n\nimport \"github.com/bilus/bennu\"\n\n" + text
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// twoFiles loads a package of two files, a plain card among the templates.
func twoFiles(t *testing.T) templsrc.Package {
	t.Helper()
	dir := writeFiles(t, map[string]string{
		"a.templ": "templ cell(lv bennu.Ctx, c *C) {\n}\n\ntempl card(x int) {\n}\n\ntempl panel(lv bennu.Ctx, b *B) {\n}\n",
		"b.templ": "templ page(lv bennu.Ctx, b *B) {\n}\n",
	})
	pkg, err := templsrc.Load(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// names joins the templates' names with commas.
func names(group []templsrc.Template) string {
	list := make([]string, len(group))
	for i, t := range group {
		list[i] = t.Name
	}
	return strings.Join(list, ", ")
}

// TestLoadKeepsTheLiveTemplates looks up the live templates of two files, not the plain one.
func TestLoadKeepsTheLiveTemplates(t *testing.T) {
	pkg := twoFiles(t)
	for _, name := range []string{"cell", "panel", "page"} {
		if _, ok := pkg.Lookup(name); !ok {
			t.Errorf("Lookup(%s) finds nothing", name)
		}
	}
	for _, name := range []string{"card", "other.cell"} {
		if _, ok := pkg.Lookup(name); ok {
			t.Errorf("Lookup(%s) finds a template", name)
		}
	}
}

// TestLoadReadsTheTemplFilesInNameOrder lists the files Load read, and counts the rewrites.
func TestLoadReadsTheTemplFilesInNameOrder(t *testing.T) {
	dir := writeFiles(t, map[string]string{"b.templ": "", "a.templ": "", "c.go": ""})
	rewrites := 0
	rewriteFn := func(*parser.TemplateFile) error {
		rewrites++
		return nil
	}
	pkg, err := templsrc.Load(dir, rewriteFn)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, f := range pkg.Files() {
		seen = append(seen, filepath.Base(f.Path))
	}
	if want := []string{"a.templ", "b.templ"}; !slices.Equal(seen, want) || rewrites != len(want) {
		t.Errorf("Load read %v with %d rewrites, want %v with one rewrite each", seen, rewrites, want)
	}
	if pkg.Path != dir {
		t.Errorf("Path = %s, want %s", pkg.Path, dir)
	}
}

// TestLoadRejectsABrokenFile loads a package with a file that does not parse.
func TestLoadRejectsABrokenFile(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.templ": "templ broken(lv bennu.Ctx) {\n\t<div>\n}\n",
		"b.templ": "templ page(lv bennu.Ctx, b *B) {\n}\n",
	})
	if _, err := templsrc.Load(dir, nil); err == nil || !strings.Contains(err.Error(), "a.templ") {
		t.Fatalf("Load answered %v, want a rejection naming a.templ", err)
	}
}

// TestLoadRejectsABrokenSignature loads a package with a method template.
func TestLoadRejectsABrokenSignature(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.templ": "templ (c C) view(lv bennu.Ctx) {\n}\n",
		"b.templ": "templ page(lv bennu.Ctx, b *B) {\n}\n",
	})
	if _, err := templsrc.Load(dir, nil); err == nil || !strings.Contains(err.Error(), "a.templ") {
		t.Fatalf("Load answered %v, want a rejection naming a.templ", err)
	}
}

// TestFindByStateParamKeepsThePackageOrder lists the templates on a shared state type.
func TestFindByStateParamKeepsThePackageOrder(t *testing.T) {
	pkg := twoFiles(t)
	page, _ := pkg.Lookup("page")
	state, err := page.State()
	if err != nil {
		t.Fatal(err)
	}
	if got := names(pkg.FindByStateParam(state)); got != "panel, page" {
		t.Errorf("FindByStateParam(b *B) = %s, want panel, page", got)
	}
	cell, _ := pkg.Lookup("cell")
	if state, err = cell.State(); err != nil {
		t.Fatal(err)
	}
	if got := names(pkg.FindByStateParam(state)); got != "cell" {
		t.Errorf("FindByStateParam(c *C) = %s, want cell", got)
	}
}
