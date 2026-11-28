package generator2_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator2"
	"github.com/bilus/bennu/internal/gentest"
)

// TestGenerate runs the cases of every YAML file in testdata, one subtest
// per file.
func TestGenerate(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("testdata holds no YAML file")
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".yaml"), func(t *testing.T) {
			gentest.RunFile(t, generator2.Generate, file)
		})
	}
}

// selective is a module with a static page and a page that generator2
// cannot generate.
var selective = map[string]string{
	"state.go":      "package main\n\ntype Counter struct{ N int }\n",
	"hello.templ":   "package main\n\nimport \"github.com/bilus/bennu\"\n\ntempl hello(lv bennu.Ctx) {\n\t<h1>Hi</h1>\n}\n",
	"counter.templ": "package main\n\nimport \"github.com/bilus/bennu\"\n\ntempl counter(lv bennu.Ctx, c *Counter) {\n\tif c.N > 0 {\n\t\t<p>positive</p>\n\t}\n}\n",
}

func TestGenerateFiles(t *testing.T) {
	dir := gentest.WriteModule(t, "generate.test", selective)
	if err := generator2.Generate(dir); err == nil {
		t.Fatal("Generate accepts counter.templ, so the module proves nothing about a choice of files")
	}
	if err := generator2.GenerateFiles(dir, filepath.Join(dir, "hello.templ")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"hello_templ.go":   true,
		"hello_live.go":    true,
		"counter_templ.go": false,
		"counter_live.go":  false,
	} {
		_, err := os.Stat(filepath.Join(dir, name))
		if got := err == nil; got != want {
			t.Errorf("the file %s exists: %v, want %v", name, got, want)
		}
	}
}

func TestGenerateFiles_UnknownFile(t *testing.T) {
	dir := gentest.WriteModule(t, "generate.test", selective)
	missing := filepath.Join(dir, "missing.templ")
	err := generator2.GenerateFiles(dir, filepath.Join(dir, "hello.templ"), missing)
	if want := missing + ": no templ file of this name under " + dir; err == nil || err.Error() != want {
		t.Errorf("got the error %v, want %s", err, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "hello_templ.go")); err == nil {
		t.Error("the failed run wrote hello_templ.go")
	}
}

func TestGenerateFiles_RelativePaths(t *testing.T) {
	dir := gentest.WriteModule(t, "generate.test", selective)
	t.Chdir(dir)
	if err := generator2.GenerateFiles(".", "hello.templ"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "hello_live.go")); err != nil {
		t.Error(err)
	}
}

func TestGenerate_RelativeDir(t *testing.T) {
	dir := gentest.WriteModule(t, "generate.test", map[string]string{"hello.templ": selective["hello.templ"]})
	t.Chdir(dir)
	if err := generator2.Generate("."); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "hello_live.go")); err != nil {
		t.Error(err)
	}
}
