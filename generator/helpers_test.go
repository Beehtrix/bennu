// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/generator"
	"github.com/bilus/live-templ/internal/testcases"
)

// livegenIn writes the template into dir, runs livegen and returns the generated file.
func livegenIn(t *testing.T, dir, template string) (string, error) {
	t.Helper()
	path := filepath.Join(dir, "p.templ")
	src := "package fixture\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + template + "\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generator.Generate(path); err != nil {
		return "", err
	}
	out, err := os.ReadFile(filepath.Join(dir, "p_live.go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out), nil
}

// livegen runs the generator over a template, in a directory of its own.
func livegen(t *testing.T, template string) (string, error) {
	t.Helper()
	return livegenIn(t, t.TempDir(), template)
}

// withoutDirectives is the generated source without its line directives.
func withoutDirectives(src string) string {
	return regexp.MustCompile(`/\*line [^*]*\*/`).ReplaceAllString(src, "")
}

// livegenCase is a test case of a generator table-driven test.
type livegenCase struct {
	Name     string
	State    string
	Template string
	Want     string
	Rejects  string
}

// runTestCases runs check as a subtest on each test case of the named file.
func runTestCases(t *testing.T, name string, check func(t *testing.T, c livegenCase)) {
	t.Helper()
	for _, c := range testcases.Read[livegenCase](t, filepath.Join("testdata", "testcases", name+".yaml")) {
		t.Run(c.Name, func(t *testing.T) { check(t, c) })
	}
}

// compileCase is a fixture with one of its wanted compiler messages.
type compileCase struct {
	Fixture string
	Want    string
}

// livegenWith writes the state type's Go source beside the template, then runs livegen.
func livegenWith(t *testing.T, state, template string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	src := "package fixture\n\nimport \"github.com/bilus/live-templ/live\"\n\n" + state + "\n"
	if err := os.WriteFile(filepath.Join(dir, "state.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return livegenIn(t, dir, template)
}

// copyFixture copies a testdata directory, with its subdirectories, into a temporary directory.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", name))); err != nil {
		t.Fatal(err)
	}
	return dir
}

// livegenBeside runs the generator over a template beside a fixture's files.
func livegenBeside(t *testing.T, fixture, template string) (string, error) {
	t.Helper()
	return livegenIn(t, copyFixture(t, fixture), template)
}

// compileFixture generates a fixture in its own module and returns the compiler's output.
func compileFixture(t *testing.T, name string) string {
	t.Helper()
	return buildFixture(t, generateFixture(t, name))
}

// generateFixture copies a fixture into a module of its own and runs livegen there.
func generateFixture(t *testing.T, name string) string {
	t.Helper()
	dir := fixtureModule(t, name)
	generateModule(t, dir, filepath.Join(dir, "p.templ"))
	return dir
}

// fixtureModule copies a fixture into a module of its own, named fixture.
func fixtureModule(t *testing.T, name string) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	dir := copyFixture(t, name)
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	gomod := fmt.Sprintf("module fixture\n\n%s\n\nrequire github.com/bilus/live-templ v0.0.0\n\nreplace github.com/bilus/live-templ => %s\n", goDirective(t, root), root)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// generateModule runs livegen over path in the module at dir, then tidies the module.
func generateModule(t *testing.T, dir, path string) {
	t.Helper()
	if err := generator.Generate(path); err != nil {
		t.Fatalf("livegen rejected the fixture: %v", err)
	}
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy: %v\n%s", err, out)
	}
}

// buildFixture returns the compiler's output for a fixture's module.
func buildFixture(t *testing.T, dir string) string {
	t.Helper()
	build := exec.Command("go", "build", ".")
	build.Dir = dir
	out, _ := build.CombinedOutput()
	return string(out)
}

// stockTemplGenerate writes a template's _templ.go the way the templ command does.
func stockTemplGenerate(t *testing.T, path string) {
	t.Helper()
	tf, err := parser.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := templgen.Generate(tf, &b, templgen.WithFileName(path)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(strings.TrimSuffix(path, ".templ")+"_templ.go", b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// goDirective is the go line of the module's go.mod.
func goDirective(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "go ") {
			return line
		}
	}
	t.Fatal("go.mod has no go directive")
	return ""
}
