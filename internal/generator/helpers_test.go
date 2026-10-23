// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	templgen "github.com/a-h/templ/generator"
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/generator"
	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/transform"
)

// generateIn writes the template into dir, runs the bennu CLI, and returns the output.
func generateIn(t *testing.T, dir, template string) (string, error) {
	t.Helper()
	path := filepath.Join(dir, "p.templ")
	src := "package fixture\n\nimport \"github.com/bilus/bennu\"\n\n" + template + "\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generator.Generate(path, transform.Default()...); err != nil {
		return "", err
	}
	out, err := os.ReadFile(filepath.Join(dir, "p_live.go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out), nil
}

// generate runs the generator over a template, in a directory of its own.
func generate(t *testing.T, template string) (string, error) {
	t.Helper()
	return generateIn(t, t.TempDir(), template)
}

// withoutDirectives is the generated source without its line directives.
func withoutDirectives(src string) string {
	return regexp.MustCompile(`/\*line [^*]*\*/`).ReplaceAllString(src, "")
}

// generatorCase is a test case of a generator table-driven test.
type generatorCase struct {
	Name     string
	State    string
	Template string
	Want     string
	Rejects  string
}

// runTestCases runs check as a subtest on each test case of the named file.
func runTestCases(t *testing.T, name string, check func(t *testing.T, c generatorCase)) {
	t.Helper()
	for _, c := range testcases.Read[generatorCase](t, filepath.Join("testdata", "testcases", name+".yaml")) {
		t.Run(c.Name, func(t *testing.T) { check(t, c) })
	}
}

// compileCase is a fixture with one of its wanted compiler messages.
type compileCase struct {
	Fixture string
	Want    string
}

// generateWith writes the state's Go source beside the template, then runs the bennu CLI.
func generateWith(t *testing.T, state, template string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	src := "package fixture\n\nimport \"github.com/bilus/bennu\"\n\n" + state + "\n"
	if err := os.WriteFile(filepath.Join(dir, "state.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return generateIn(t, dir, template)
}

// generateWithModule runs the bennu CLI in a fixture module copy holding the state.
func generateWithModule(t *testing.T, fixture, state, template string) (string, error) {
	t.Helper()
	dir := fixtureModule(t, fixture)
	src := "package fixture\n\nimport \"github.com/bilus/bennu\"\n\n" + state + "\n"
	if err := os.WriteFile(filepath.Join(dir, "state.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return generateIn(t, dir, template)
}

// copyFixture copies a testdata directory, with its subdirectories, into a temporary directory.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	copyTestdata(t, dir, name)
	return dir
}

// copyTestdata copies the testdata directory name, with its subdirectories, into dir.
func copyTestdata(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", name))); err != nil {
		t.Fatal(err)
	}
}

// generateWithFixture runs the generator over a template beside a fixture's files.
func generateWithFixture(t *testing.T, fixture, template string) (string, error) {
	t.Helper()
	return generateIn(t, copyFixture(t, fixture), template)
}

// compileFixture generates a fixture in its own module and returns the compiler's output.
func compileFixture(t *testing.T, name string) string {
	t.Helper()
	return buildFixture(t, generateFixture(t, name))
}

// generateFixture copies a fixture into its own module and runs the bennu CLI there.
func generateFixture(t *testing.T, name string) string {
	t.Helper()
	dir := fixtureModule(t, name)
	generateModule(t, dir, filepath.Join(dir, "p.templ"))
	return dir
}

// fixtureModule copies a fixture into a module of its own, named fixture.
func fixtureModule(t *testing.T, name string) string {
	t.Helper()
	dir := copyFixture(t, name)
	makeModule(t, dir)
	return dir
}

// makeModule makes dir a module named fixture, with bennu replaced by this checkout.
func makeModule(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	gomod := fmt.Sprintf("module fixture\n\n%s\n\nrequire github.com/bilus/bennu v0.0.0\n\nreplace github.com/bilus/bennu => %s\n", goDirective(t, root), root)
	writeFile(t, filepath.Join(dir, "go.mod"), gomod)
}

// generateModule runs the bennu CLI over path in dir's module, then tidies it.
func generateModule(t *testing.T, dir, path string) {
	t.Helper()
	if err := generator.Generate(path, transform.Default()...); err != nil {
		t.Fatalf("bennu rejected the fixture: %v", err)
	}
	runGo(t, dir, "mod", "tidy")
}

// runGo runs go with the arguments in the directory, or fails the test.
func runGo(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// goTest runs go test in the directory and returns its output, failing or not.
func goTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"test", "-count=1"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("go test: %v", err)
	}
	return string(out)
}

// readFile returns a file's text, or fails the test.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeFile writes a file's text, or fails the test.
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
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
