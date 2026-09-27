// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
)

// TestRenderMatchesTempl checks each template's tree against templ's render, in every state.
func TestRenderMatchesTempl(t *testing.T) {
	type testCase struct{ Name, Body string }
	cases := testcases.Read[testCase](t, "testdata/testcases/render.yaml")
	dir := fixtureModule(t, "render")
	var templates, entries strings.Builder
	for i, c := range cases {
		fn := fmt.Sprintf("case%02d", i+1)
		fmt.Fprintf(&templates, "templ %s(lv live.Ctx, s *S) {\n\t%s\n}\n\n", fn, c.Body)
		fmt.Fprintf(&entries, "\t%s: {%s, %sTree},\n", strconv.Quote(c.Name), fn, fn)
	}
	writeFile(t, filepath.Join(dir, "cases.templ"), casesHeader(templates.String())+templates.String())
	writeFile(t, filepath.Join(dir, "cases.go"), "package fixture\n\n// Cases maps each test case's name to its template's renders.\nvar Cases = map[string]Case{\n"+entries.String()+"}\n")
	generateModule(t, dir, dir)
	probe := exec.Command("go", "test", "-count=1", "-run", "TestProbe", ".")
	probe.Dir = dir
	out, err := probe.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("go test: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatalf("the probe did not run:\n%s", out)
	}
	var report map[string]map[string]struct{ Templ, Tree, Error string }
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			states, ok := report[c.Name]
			if !ok {
				t.Fatal("the probe did not render the template")
			}
			for _, state := range slices.Sorted(maps.Keys(states)) {
				switch r := states[state]; {
				case r.Error != "":
					t.Errorf("in the %s state: %s", state, r.Error)
				case r.Tree != r.Templ:
					t.Errorf("in the %s state the tree renders\n%s\nand templ\n%s", state, r.Tree, r.Templ)
				}
			}
		})
	}
}

// casesHeader returns the package clause and the imports for the templates.
func casesHeader(templates string) string {
	imports := []string{`"github.com/bilus/live-templ/live"`}
	if strings.Contains(templates, "strconv.") {
		imports = append(imports, `"strconv"`)
	}
	if strings.Contains(templates, "ui.") {
		imports = append(imports, `"fixture/ui"`)
	}
	return "package fixture\n\nimport (\n\t" + strings.Join(imports, "\n\t") + "\n)\n\n"
}

// writeFile writes the text to the file at path, or fails the test.
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
