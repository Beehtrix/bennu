// Package gentest tests a template generator by the behavior of the code it
// generates, never by that code's text.
package gentest

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bilus/bennu/test"
)

// requires holds the require directives of a case's module: templ, bennu
// and bennu's own dependencies. sums holds their checksums.
var (
	//go:embed testdata/requires.mod
	requires string
	//go:embed testdata/go.sum
	sums string
)

// Generator writes the Go files of the templ files under a path.
type Generator func(path string) error

// Case is a templ file with the error, build failure or page behavior
// expected from it.
type Case struct {
	Name string `yaml:"name"`
	// State is the source of state.go, containing the Go code of the state
	// types (the package clause is automatically added).
	State string `yaml:"state"` //exhaustruct:optional
	// Templ is the source of page.templ (the package clause is automatically added).
	Templ string `yaml:"templ"` //exhaustruct:optional
	// Files define one or more files of the module, mapping paths to their
	// contents.
	Files map[string]string `yaml:"files"` //exhaustruct:optional
	// Page defines the live template of the steps. Empty means "page".
	Page string `yaml:"page"` //exhaustruct:optional
	// New is the Go expression to create the state of the live template. Empty
	// means &struct{}{}.
	New string `yaml:"new"` //exhaustruct:optional
	// Plain is the Go expression of a plain template's component, such as
	// hello(). A case with it renders that component without a Ctx, instead of
	// a live page. It only supports "want" steps.
	Plain string `yaml:"plain"` //exhaustruct:optional
	// Body is a template's body. A case with it runs its steps twice, on a
	// plain and on a live template with that body, and must not have Plain,
	// Templ or Page.
	Body string `yaml:"body"` //exhaustruct:optional
	// BuildError is a part of go build's output for a module that must not
	// build. A case with it does not run any steps.
	BuildError string `yaml:"build_error"` //exhaustruct:optional
	// RenderError is a part of the error of the page's first render, which
	// must fail. A case with it does not run any steps.
	RenderError string `yaml:"render_error"` //exhaustruct:optional
	// Steps run in order on the page.
	Steps []Step `yaml:"steps"` //exhaustruct:optional
	// Error is the generator's whole error message, with path relative to the
	// module. A case with an Error does not run any steps, and must not have
	// BuildError.
	Error string `yaml:"error"` //exhaustruct:optional
	// Names of files that must not exist after the generator's run, such as a
	// component file of a templ file that fails to generate.
	Absent []string `yaml:"absent"` //exhaustruct:optional
}

// RunFile runs the cases of a YAML file against the generator.
func RunFile(t *testing.T, generate Generator, path string) {
	t.Helper()
	text, err := os.ReadFile(path) //nolint:gosec // A test names its own file of cases.
	if err != nil {
		t.Fatal(err)
	}
	var cases []Case
	dec := yaml.NewDecoder(bytes.NewReader(text))
	dec.KnownFields(true)
	if err := dec.Decode(&cases); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	Run(t, generate, cases)
}

// WriteModule writes the files into a new Go module of the name, which
// depends on this checkout of bennu, and returns the module's directory.
// Files must not include go.mod or go.sum: the kit writes both, with the
// requirements of its own testdata.
func WriteModule(t *testing.T, module string, files map[string]string) string {
	t.Helper()
	gomod := fmt.Sprintf("module %s\n\ngo 1.27\n\nreplace github.com/bilus/bennu => %s\n\n%s", module, root(t), requires)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]string{"go.mod": gomod, "go.sum": sums}
	for name, text := range files {
		all[name] = text
	}
	for name, text := range all {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// UnmarshalYAML reads a step: {click: sel}, or {want: html, in: sel}.
func (s *Step) UnmarshalYAML(n *yaml.Node) error {
	var fields struct {
		Want  *string `yaml:"want"`
		In    string  `yaml:"in"`
		Click *string `yaml:"click"`
	}
	if err := n.Decode(&fields); err != nil {
		return fmt.Errorf("decode a step: %w", err)
	}
	switch {
	case fields.Want != nil && fields.Click == nil:
		*s = Want(fields.In, *fields.Want)
	case fields.Click != nil && fields.Want == nil && fields.In == "":
		*s = Click(*fields.Click)
	default:
		return fmt.Errorf("line %d: a step holds a want, with or without in, or a click", n.Line)
	}
	return nil
}

// Step clicks an element or checks an element's inner HTML.
type Step struct {
	step test.Step
	want string
}

// Want checks the inner HTML of the element with the selector.
func Want(selector, innerHTML string) Step {
	return Step{step: test.Step{Op: "want", Sel: selector}, want: innerHTML}
}

// WantPage checks the whole rendered HTML.
func WantPage(html string) Step { return Want("", html) }

// Click sends the click event of the element with the selector.
func Click(selector string) Step {
	return Step{step: test.Step{Op: "click", Sel: selector}, want: ""}
}

// Run runs each case as a subtest against the generator.
func Run(t *testing.T, generate Generator, cases []Case) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command on the path")
	}
	for _, c := range cases {
		if c.Body != "" {
			t.Run(c.Name, func(t *testing.T) {
				for kind, c := range c.plainAndLive() {
					t.Run(kind, func(t *testing.T) { run(t, generate, c) })
				}
			})
			continue
		}
		t.Run(c.Name, func(t *testing.T) { run(t, generate, c) })
	}
}

// plainAndLive returns the case of a plain and of a live template with the
// case's body.
func (c Case) plainAndLive() map[string]Case {
	plain, live := c, c
	plain.Body, live.Body = "", ""
	plain.Templ = "templ view() {\n" + c.Body + "\n}"
	plain.Plain = "view()"
	live.Templ = "import \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx) {\n" + c.Body + "\n}"
	return map[string]Case{"plain": plain, "live": live}
}

func run(t *testing.T, generate Generator, c Case) {
	files := map[string]string{
		"state.go":   "package main\n\n" + c.State + "\n",
		"page.templ": "package main\n\n" + c.Templ + "\n",
	}
	for name, text := range c.Files {
		files[name] = text
	}
	if c.Error == "" && c.BuildError == "" {
		files["main.go"] = driver(c)
	}
	dir := WriteModule(t, "gentest.case", files)
	err := generate(dir)
	if c.Error != "" {
		got := "no error"
		if err != nil {
			got = strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
		}
		if got != c.Error {
			t.Errorf("the generator reports\n%s\nwant\n%s", got, c.Error)
		}
		for _, name := range c.Absent {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
				t.Errorf("the failed run left the file %s", name)
			}
		}
		return
	}
	if err != nil {
		t.Fatalf("the generator reports\n%v", err)
	}
	goCommand(t, dir, nil, "mod", "tidy")
	if c.BuildError != "" {
		cmd := exec.Command("go", "build", "./...")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), c.BuildError) {
			t.Errorf("go build ends with %v and prints\n%s\nwant a failure with %q", err, out, c.BuildError)
		}
		return
	}
	if c.RenderError != "" {
		c.Steps = []Step{WantPage("")} // the first step reports the render's error
	}
	steps := make([]test.Step, len(c.Steps))
	for i, s := range c.Steps {
		steps[i] = s.step
	}
	encoded, err := json.Marshal(steps)
	if err != nil {
		t.Fatal(err)
	}
	out := goCommand(t, dir, []string{"GENTEST_STEPS=" + string(encoded)}, "run", ".")
	var results []test.Result
	if err := json.Unmarshal(out, &results); err != nil || len(results) != len(steps) {
		t.Fatalf("the driver printed\n%s", out)
	}
	if c.RenderError != "" {
		if got := results[0].Err; !strings.Contains(got, c.RenderError) {
			t.Errorf("the render reports %q, want a failure with %q", got, c.RenderError)
		}
		return
	}
	for i, r := range results {
		s := c.Steps[i]
		switch {
		case r.Err != "":
			t.Fatalf("step %d, %s %s: %s", i+1, s.step.Op, s.step.Sel, r.Err)
		case s.step.Op == "want" && r.Got != s.want:
			t.Errorf("step %d: the element %s holds %q, want %q", i+1, s.step.Sel, r.Got, s.want)
		}
	}
}

// driver returns the main file of a case's module: it runs the steps of the
// environment variable GENTEST_STEPS on the case's page and prints the
// results as JSON.
func driver(c Case) string {
	if c.Plain != "" {
		return fmt.Sprintf(`package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/bilus/bennu/test"
)

func main() {
	var steps []test.Step
	if err := json.Unmarshal([]byte(os.Getenv("GENTEST_STEPS")), &steps); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(test.ComponentSteps(%s, steps)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`, c.Plain)
	}
	page := c.Page
	if page == "" {
		page = "page"
	}
	tree, state := page+"Tree", c.New
	if state == "" {
		tree = "func(lv bennu.Ctx, _ *struct{}) (*livegen.Tree, error) { return " + page + "Tree(lv) }"
		state = "&struct{}{}"
	}
	return fmt.Sprintf(`package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/livegen"
	"github.com/bilus/bennu/test"
)

var _ *livegen.Tree

func main() {
	var steps []test.Step
	if err := json.Unmarshal([]byte(os.Getenv("GENTEST_STEPS")), &steps); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lv := bennu.NewCtx(context.Background(), "/", &url.URL{Path: "/"}, nil, false)
	if err := json.NewEncoder(os.Stdout).Encode(test.RunSteps(lv, %s, %s, steps)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`, tree, state)
}

// root returns the directory of the bennu module, two levels above this file.
func root(t *testing.T) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("gentest: no path of its own source file")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// goCommand runs the go command in the directory and returns its standard
// output, or fails the test with both outputs.
func goCommand(t *testing.T, dir string, env []string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("go", args...) //nolint:gosec // The kit's own code passes the arguments.
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go %s: %v\n%s%s", strings.Join(args, " "), err, stdout.Bytes(), stderr.Bytes())
	}
	return stdout.Bytes()
}
