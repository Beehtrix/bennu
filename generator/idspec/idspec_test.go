// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package idspec_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/generator"
	"github.com/bilus/live-templ/internal/testcases"
)

// TestComponentIDs checks the rejection, events and routes of each test case.
func TestComponentIDs(t *testing.T) {
	type testCase struct{ Name, Template, Events, Routes, Rejects string }
	type callee struct{ Name, File, Template string }
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	cases := testcases.Read[testCase](t, "testdata/testcases/component-ids.yaml")
	callees := testcases.Read[callee](t, "testdata/testcases/callees.yaml")
	module := fixtureModule(t)
	rejections := make([]error, len(cases))
	for i, c := range cases {
		bodies := map[string]string{}
		for _, k := range callees {
			if k.Name == "cell" || strings.Contains(c.Template, "@"+k.Name+"(") {
				bodies[k.File] += k.Template + "\n\n"
			}
		}
		bodies["p.templ"] += c.Template + "\n"
		dir := filepath.Join(module, caseDir(i))
		writeCase(t, dir, bodies, strconv.Quote("fixture/"+caseDir(i)))
		if rejections[i] = generateAll(dir); rejections[i] != nil {
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
		}
	}
	runGo(t, module, "mod", "tidy")
	out := goTest(t, module)
	for i, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if c.Rejects != "" {
				if err := rejections[i]; err == nil || !strings.Contains(err.Error(), c.Rejects) {
					t.Fatalf("livegen answered %v, want a rejection naming %q", err, c.Rejects)
				}
				return
			}
			if err := rejections[i]; err != nil {
				t.Fatalf("livegen rejected the page: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(module, caseDir(i), "report.json"))
			if err != nil {
				t.Fatalf("the probe did not run:\n%s", outputFor(out, caseDir(i)))
			}
			var got struct{ Events, Routes, Errors []string }
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Errors) > 0 {
				t.Errorf("the probe found: %s", strings.Join(got.Errors, "; "))
			}
			if name, ok := duplicate(got.Events); ok {
				t.Errorf("two components share the event %s in %v", name, got.Events)
			}
			if want := list(c.Events); want != nil && !slices.Equal(got.Events, want) {
				t.Errorf("the page's events are %v, want %v", got.Events, want)
			}
			if want := list(c.Routes); !slices.Equal(got.Routes, want) {
				t.Errorf("the events change %v, want %v", got.Routes, want)
			}
		})
	}
}

// fixtureModule creates the module for the cases and generates the package ui.
func fixtureModule(t *testing.T) string {
	t.Helper()
	module := t.TempDir()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := fmt.Sprintf("module fixture\n\n%s\n\nrequire github.com/bilus/live-templ v0.0.0\n\nreplace github.com/bilus/live-templ => %s\n", goLine(t, root), root)
	writeFile(t, filepath.Join(module, "go.mod"), gomod)
	ui := filepath.Join(module, "ui")
	if err := os.MkdirAll(ui, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tally.go", "counter.templ"} {
		writeFile(t, filepath.Join(ui, name), readFile(t, filepath.Join("testdata", "fixture", "ui", name)))
	}
	if err := generator.Generate(filepath.Join(ui, "counter.templ")); err != nil {
		t.Fatalf("livegen rejected the ui package: %v", err)
	}
	return module
}

// writeCase writes a case's package: state.go, the probe and the templates.
func writeCase(t *testing.T, dir string, bodies map[string]string, importPath string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "state.go"), readFile(t, filepath.Join("testdata", "fixture", "state.go")))
	probe := strings.ReplaceAll(readFile(t, filepath.Join("testdata", "fixture", "probe_test.go")), `"fixture/page"`, importPath)
	writeFile(t, filepath.Join(dir, "probe_test.go"), probe)
	for name, body := range bodies {
		writeFile(t, filepath.Join(dir, name), templHeader(body)+body)
	}
}

// templHeader returns the package clause and imports for a template file's body.
func templHeader(body string) string {
	imports := `import "github.com/bilus/live-templ/live"`
	if strings.Contains(body, "ui.") {
		imports = "import (\n\t\"fixture/ui\"\n\t\"github.com/bilus/live-templ/live\"\n)"
	}
	return "package p\n\n" + imports + "\n\n"
}

// generateAll runs livegen over each .templ file and returns the first error.
func generateAll(dir string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*.templ"))
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := generator.Generate(path); err != nil {
			return err
		}
	}
	return nil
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

// goTest runs every case's probe and returns go's output, including failures.
func goTest(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("go", "test", "-count=1", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("go test: %v", err)
	}
	return string(out)
}

// outputFor returns go's output lines about the case's package.
func outputFor(out, pkg string) string {
	about := regexp.MustCompile(`fixture/` + pkg + `(\s|$)`)
	var lines []string
	in := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "ok") || strings.HasPrefix(line, "FAIL") || strings.HasPrefix(line, "?") {
			in = about.MatchString(line)
		}
		if in {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// caseDir returns the package directory of the case at the index.
func caseDir(i int) string { return fmt.Sprintf("c%02d", i+1) }

// list splits a comma-separated value, or returns nothing for an empty one.
func list(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return parts
}

// duplicate returns the first name that appears twice in the list.
func duplicate(names []string) (string, bool) {
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return name, true
		}
		seen[name] = true
	}
	return "", false
}

// goLine returns the go line of the go.mod in the directory.
func goLine(t *testing.T, root string) string {
	t.Helper()
	for _, line := range strings.Split(readFile(t, filepath.Join(root, "go.mod")), "\n") {
		if strings.HasPrefix(line, "go ") {
			return line
		}
	}
	t.Fatal("no go line in the module's go.mod")
	return ""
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
