// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/generator"
	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/transform"
)

// TestMarkupParser checks the bennu CLI's tree for each body, or its rejection.
func TestMarkupParser(t *testing.T) {
	type testCase struct{ Name, Body, Statics, Slots, Rejects string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/markup-parser.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			out, err := generate(t, "templ p(lv bennu.Ctx, s, a, b string, xs []string) {\n\t"+c.Body+"\n}")
			if c.Rejects != "" {
				if err == nil || !strings.Contains(err.Error(), c.Rejects) {
					t.Fatalf("bennu answered %v, want a rejection naming %s", err, c.Rejects)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			want.WriteString("\tt_qd1 := livegen.New(pTreeStatics[0])\n")
			if c.Slots != "" {
				for i, expr := range strings.Split(c.Slots, ", ") {
					fmt.Fprintf(&want, "\tt_qd1.Set(%d, livegen.Text(%s))\n", i, expr)
				}
			}
			statics := fmt.Sprintf("var pTreeStatics = [][]string{\n\t{%s},\n", c.Statics)
			if out := withoutDirectives(out); !strings.Contains(out, want.String()) || !strings.Contains(out, statics) {
				t.Fatalf("bennu wrote\n%s\nwant\n%s\nand\n%s", out, want.String(), statics)
			}
		})
	}
}

// checkGenerated matches the bennu CLI's output against the test case's want.
func checkGenerated(t *testing.T, c generatorCase, out string, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, c.Want) {
		t.Fatalf("bennu wrote\n%s\nwant %s", out, c.Want)
	}
}

// checkRejected matches the bennu CLI's error against the test case's rejects.
func checkRejected(t *testing.T, c generatorCase, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), c.Rejects) {
		t.Fatalf("bennu answered %v, want a rejection naming %s", err, c.Rejects)
	}
}

// TestGenerate checks the generated file of each test case against its want.
func TestGenerate(t *testing.T) {
	runTestCases(t, "generate", func(t *testing.T, c generatorCase) {
		out, err := generate(t, c.Template)
		checkGenerated(t, c, withoutDirectives(out), err)
	})
}

// TestGenerateRejects checks that the bennu CLI rejects each template with the test case's reason.
func TestGenerateRejects(t *testing.T) {
	runTestCases(t, "generate-rejects", func(t *testing.T, c generatorCase) {
		_, err := generate(t, c.Template)
		checkRejected(t, c, err)
	})
}

// TestDirectivesUseBaseNames checks that directives name p.templ and
// p_live.go without a directory. It changes into a temporary directory and
// generates sub/p.templ there, matching the relative paths that make tangle
// supplies from the repository root.
func TestDirectivesUseBaseNames(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "sub", "p.templ"), "package fixture\n\nimport \"github.com/bilus/bennu\"\n\ntempl p(lv bennu.Ctx, s string) {\n\t<b>{ s }</b>\n}\n")
	t.Chdir(dir)
	if err := generator.Generate(filepath.Join("sub", "p.templ"), transform.Default()...); err != nil {
		t.Fatal(err)
	}
	out := readFile(t, filepath.Join("sub", "p_live.go"))
	if strings.Contains(out, "line sub") || !strings.Contains(out, "/*line p.templ:") || !strings.Contains(out, "/*line p_live.go:") {
		t.Fatalf("the directives name the files by more than their base names:\n%s", out)
	}
}

// TestAClassExpressionErrorPointsAtTheTemplate compiles a class expression
// with an undeclared identifier and checks that the compiler reports the
// identifier's line and column in the template. A line directive after a
// comma would point at the comma itself, because gofmt moves a comment after
// a comma to its left.
func TestAClassExpressionErrorPointsAtTheTemplate(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "class-error", "p.templ"))
	i := strings.Index(src, "missing")
	line, col := strings.Count(src[:i], "\n")+1, i-strings.LastIndex(src[:i], "\n")
	want := fmt.Sprintf("p.templ:%d:%d: undefined: missing", line, col)
	if out := compileFixture(t, "class-error"); !strings.Contains(out, want) {
		t.Fatalf("the compiler said %q, want %q", out, want)
	}
}

// TestParameters checks what the bennu CLI writes to bind phx-value attributes to handler parameters.
func TestParameters(t *testing.T) {
	runTestCases(t, "parameters", func(t *testing.T, c generatorCase) {
		out, err := generateWith(t, c.State, c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestParametersRejects checks that the bennu CLI rejects each binding with the test case's reason.
func TestParametersRejects(t *testing.T) {
	runTestCases(t, "parameters-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}

// TestAPlainTemplateGetsNoTreeFunction checks that the bennu CLI leaves a template without bennu.Ctx to templ.
func TestAPlainTemplateGetsNoTreeFunction(t *testing.T) {
	out, err := generate(t, "templ badge(n int) {\n\t<i>{ n }</i>\n}\n\ntempl p(lv bennu.Ctx, b *B) {\n\t<div>@badge(3)</div>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "badgeTree") || !strings.Contains(out, "func pTree(") {
		t.Fatalf("bennu wrote %s, want a tree function for p alone", out)
	}
}

// TestABrokenSiblingFailsThePage checks that the error names the sibling that does not parse.
func TestABrokenSiblingFailsThePage(t *testing.T) {
	dir := t.TempDir()
	broken := "package fixture\n\ntempl broken() {\n\t<div>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "broken.templ"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := generateIn(t, dir, "templ p(lv bennu.Ctx, b *B) {\n\t<div>x</div>\n}")
	if err == nil || !strings.Contains(err.Error(), "broken.templ") {
		t.Fatalf("bennu answered %v, want a rejection naming broken.templ", err)
	}
}

// TestOneTablePerStateType checks that two templates on one state type get one table.
func TestOneTablePerStateType(t *testing.T) {
	out, err := generate(t, "templ cell(lv bennu.Ctx, c *C) {\n\t<b phx-click={ c.Inc }>+</b>\n}\n\ntempl view(lv bennu.Ctx, v *C) {\n\t<i phx-click={ v.Dec }>-</i>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out, "DispatchTable() livegen.DispatchTable"); got != 1 {
		t.Fatalf("bennu wrote %d tables for C, want one:\n%s", got, out)
	}
}

// TestAnotherFileOwnsTheTable checks that the first file's template writes the shared table.
func TestAnotherFileOwnsTheTable(t *testing.T) {
	dir := t.TempDir()
	first := "package fixture\n\nimport \"github.com/bilus/bennu\"\n\ntempl first(lv bennu.Ctx, c *C) {\n\t<b phx-click={ c.Inc }>+</b>\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "a.templ"), []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := generateIn(t, dir, "templ p(lv bennu.Ctx, c *C) {\n\t<i phx-click={ c.Dec }>-</i>\n}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "DispatchTable()") {
		t.Fatalf("bennu wrote a table into p_live.go, want it in a_live.go:\n%s", out)
	}
	if err := generator.Generate(filepath.Join(dir, "a.templ"), transform.Default()...); err != nil {
		t.Fatal(err)
	}
	owner, err := os.ReadFile(filepath.Join(dir, "a_live.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(owner), `"Dec"`) {
		t.Fatalf("a_live.go lacks the entry of p:\n%s", owner)
	}
}

// TestFormHandlers checks the bennu CLI's entries for handlers on form fields.
func TestFormHandlers(t *testing.T) {
	runTestCases(t, "forms", func(t *testing.T, c generatorCase) {
		out, err := generateWithFixture(t, "forms", c.Template)
		checkGenerated(t, c, out, err)
	})
}

// TestFormHandlersRejects checks the bennu CLI rejects each form handler with the case's reason.
func TestFormHandlersRejects(t *testing.T) {
	runTestCases(t, "forms-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWithFixture(t, "forms", c.Template)
		checkRejected(t, c, err)
	})
}

// TestFormIDs checks which forms with phx-change the bennu CLI rejects for a missing id.
func TestFormIDs(t *testing.T) {
	runTestCases(t, "form-ids", func(t *testing.T, c generatorCase) {
		_, err := generateWithFixture(t, "forms", c.Template)
		if c.Rejects != "" {
			checkRejected(t, c, err)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	})
}

// TestFormTargetsRejects checks the bennu CLI rejects each form's for target with the case's reason.
func TestFormTargetsRejects(t *testing.T) {
	runTestCases(t, "form-targets-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}

// TestFormHandlersReadImportedTypes checks that named types from another package in the fixture's module fill.
func TestFormHandlersReadImportedTypes(t *testing.T) {
	dir := fixtureModule(t, "forms-imported")
	runTestCases(t, "forms-imported", func(t *testing.T, c generatorCase) {
		out, err := generateIn(t, dir, c.Template)
		if c.Rejects != "" {
			checkRejected(t, c, err)
			return
		}
		checkGenerated(t, c, out, err)
	})
}

// TestFormFieldsRejects checks the rejection of each form with a broken field rule.
func TestFormFieldsRejects(t *testing.T) {
	runTestCases(t, "forms-fields-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWith(t, c.State, c.Template)
		checkRejected(t, c, err)
	})
}

// TestFormHandlersRejectImportedTypes checks the rejection of another package's unsupported field types.
func TestFormHandlersRejectImportedTypes(t *testing.T) {
	runTestCases(t, "forms-imported-rejects", func(t *testing.T, c generatorCase) {
		_, err := generateWithModule(t, "forms-imported", c.State, c.Template)
		checkRejected(t, c, err)
	})
}

// TestFormEntriesCompile checks the generated fill compiles against the form package.
func TestFormEntriesCompile(t *testing.T) {
	if out := compileFixture(t, "forms"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestFormEntriesCompileWithAShadowingName builds the fixture of a template whose state parameter is named form.
func TestFormEntriesCompileWithAShadowingName(t *testing.T) {
	if out := compileFixture(t, "forms-shadow"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestAnAliasedBennuCompiles builds a fixture whose template file imports Bennu as b.
func TestAnAliasedBennuCompiles(t *testing.T) {
	if out := compileFixture(t, "bennu-alias"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestCompileContract compiles each fixture and matches the compiler's messages.
func TestCompileContract(t *testing.T) {
	wants := map[string][]string{}
	for _, c := range testcases.Read[compileCase](t, "testdata/testcases/compile.yaml") {
		wants[c.Fixture] = append(wants[c.Fixture], c.Want)
	}
	for fixture, messages := range wants {
		t.Run(fixture, func(t *testing.T) {
			out := compileFixture(t, fixture)
			for _, want := range messages {
				if !strings.Contains(out, want) {
					t.Fatalf("the compiler said %q, want %s", out, want)
				}
			}
		})
	}
}

// TestPromotedHandlerCompiles compiles the promoted fixture. Its handler =Reset=
// takes no =lv= and reaches =T= from the embedded =base=, so the bennu CLI finds the
// method on =base=, calls it without =lv=, and keys the entry =Reset=, the
// name =livegen.On= renders.
func TestPromotedHandlerCompiles(t *testing.T) {
	if out := compileFixture(t, "promoted"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestDeclaredNameCompiles checks that the names fixture compiles with its
// call to helpers.Shout. The function belongs to fixture/lib, which declares
// package helpers, so the generated file must retain that import under its
// declared name.
func TestDeclaredNameCompiles(t *testing.T) {
	if out := compileFixture(t, "names"); out != "" {
		t.Fatalf("the compiler said %q", out)
	}
}

// TestAStockRegenerationFailsToCompile generates the forms fixture, writes its
// =_templ.go= again the way the templ command does, and checks that the build
// fails on the bennu CLI's guard. Without it the guard could vanish from one file, or
// the reference from the other, and a stock regeneration would pass unnoticed.
func TestAStockRegenerationFailsToCompile(t *testing.T) {
	dir := generateFixture(t, "forms")
	stockTemplGenerate(t, filepath.Join(dir, "p.templ"))
	if out := buildFixture(t, dir); !strings.Contains(out, "undefined: bennu_p") {
		t.Fatalf("the compiler said %q, want undefined: bennu_p", out)
	}
}
