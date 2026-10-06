// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/testcases"
)

// TestParseType checks the parts of each spelling of a type.
func TestParseType(t *testing.T) {
	type testCase struct{ Description, Text, Pointer, Pkg, Name string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-type.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.ParseType(c.Text)
			if err != nil {
				t.Fatal(err)
			}
			if got.Text != c.Text || strconv.FormatBool(got.Pointer) != c.Pointer || got.Pkg != c.Pkg || got.Name != c.Name {
				t.Errorf("ParseType(%s) = %+v, want pointer %s, pkg %q and name %q", c.Text, got, c.Pointer, c.Pkg, c.Name)
			}
		})
	}
}

// TestParamString parses a parameter and writes it back.
func TestParamString(t *testing.T) {
	params, err := gosrc.ParseParams("lv Ctx, c *counter")
	if err != nil {
		t.Fatal(err)
	}
	if got := params[1].String(); got != "c *counter" {
		t.Fatalf("String = %q, want c *counter", got)
	}
}

// TestUnderlying checks that Underlying returns the expected declared type
// for each named type in the fixture package.
func TestUnderlying(t *testing.T) {
	type testCase struct{ Description, Type, Expected, Path string }
	pkg, err := gosrc.Parse("testdata/pkg", gosrc.NewNames())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/underlying.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			ref, err := gosrc.ParseType(c.Type)
			if err != nil {
				t.Fatal(err)
			}
			typ, _ := pkg.Type(ref)
			if got := typ.Underlying(); got != c.Expected {
				t.Errorf("Underlying(%s) = %q, want %q", c.Type, got, c.Expected)
			}
			if got := typ.UnderlyingPath(); got != c.Path {
				t.Errorf("UnderlyingPath(%s) = %q, want %q", c.Type, got, c.Path)
			}
		})
	}
}

// TestFieldType resolves each path of fields through the scan of the fixture package.
func TestFieldType(t *testing.T) {
	type testCase struct{ Description, Root, Path, Expected string }
	pkg, err := gosrc.Parse("testdata/pkg", gosrc.NewNames())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/field-type.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			root, err := gosrc.ParseType(c.Root)
			if err != nil {
				t.Fatal(err)
			}
			var path []string
			if c.Path != "" {
				path = strings.Split(c.Path, ".")
			}
			got, ok := pkg.FieldType(root, path...)
			if ok != (c.Expected != "") || got.Text != c.Expected {
				t.Errorf("FieldType(%s, %s) = %q, %v, want %q", c.Root, c.Path, got.Text, ok, c.Expected)
			}
		})
	}
}

// TestParseRecordsMethodsByReceiverType reads the fixture directory: the method on
// the pointer and the one on the value reach the type, while the method in the
// test file, the generic receiver, the plain function and a reference into
// another package find nothing.
func TestParseRecordsMethodsByReceiverType(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", gosrc.NewNames())
	if err != nil {
		t.Fatal(err)
	}
	thermostat, err := gosrc.ParseType("*Thermostat")
	if err != nil {
		t.Fatal(err)
	}
	th, ok := pkg.Type(thermostat)
	if !ok {
		t.Fatal("Thermostat not found")
	}
	set, ok := th.Method("Set")
	if !ok {
		t.Fatal("Set not found on Thermostat")
	}
	if len(set.Params) != 2 || set.Params[0].Name != "lv" || set.Params[0].Type.Text != "Ctx" || set.Params[1].Name != "degrees" || set.Params[1].Type.Text != "int" {
		t.Fatalf("Set has parameters %v, want lv Ctx and degrees int", set.Params)
	}
	if _, ok := th.Method("Read"); !ok {
		t.Fatal("Read, declared on the value receiver, not found on Thermostat")
	}
	if _, ok := th.Method("TestOnly"); ok {
		t.Fatal("a method from a test file was recorded")
	}
	for _, name := range []string{"List", "helper", "Missing", "other.Thermostat"} {
		ref, err := gosrc.ParseType(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := pkg.Type(ref); ok {
			t.Fatalf("%s was found: a generic receiver, a plain function, an undeclared type and another package's type stay out", name)
		}
	}
}

// TestParseRecordsStructFields checks a struct's fields, tags and embedded types.
func TestParseRecordsStructFields(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", gosrc.NewNames())
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]gosrc.Type{}
	for _, name := range []string{"Profile", "Draft", "Thermostat"} {
		ref, err := gosrc.ParseType(name)
		if err != nil {
			t.Fatal(err)
		}
		typ, ok := pkg.Type(ref)
		if !ok {
			t.Fatalf("%s not found", name)
		}
		types[name] = typ
	}
	if email, ok := types["Profile"].Field("Email"); !ok || email.Type.Text != "string" || email.Tag("form") != "email" {
		t.Fatalf("Profile's Email is %+v, want a string field tagged email", email)
	}
	if fields := types["Profile"].Fields(); len(fields) != 3 || fields[0].Name != "Form" || fields[2].Name != "Email" {
		t.Fatalf("Profile's fields are %+v, want Form, Name and Email in order", fields)
	}
	if _, ok := types["Thermostat"].Field("Missing"); ok {
		t.Fatal("Field found Missing on Thermostat")
	}
	const formPath = "github.com/bilus/bennu/form"
	if !types["Profile"].Embeds(formPath, "Form") {
		t.Fatal("Embeds missed form.Form under the import name f")
	}
	if types["Draft"].Embeds(formPath, "Form") || types["Thermostat"].Embeds(formPath, "Form") {
		t.Fatal("Embeds took a local Form, or no embedded field, for form.Form")
	}
}

// TestParseRecordsATypeWithoutMethods finds a type declared without methods or fields.
func TestParseRecordsATypeWithoutMethods(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", gosrc.NewNames())
	if err != nil {
		t.Fatal(err)
	}
	ref, err := gosrc.ParseType("ID")
	if err != nil {
		t.Fatal(err)
	}
	id, ok := pkg.Type(ref)
	if !ok {
		t.Fatal("ID, a type without methods, not found")
	}
	if _, ok := id.Method("String"); ok {
		t.Fatal("Method found String on ID")
	}
}

// TestParseParams checks the parameters of each list, and a parameter without a type.
func TestParseParams(t *testing.T) {
	type testCase struct{ Description, List, ExpectedParams string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-params.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			params, err := gosrc.ParseParams(c.List)
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, len(params))
			for i, p := range params {
				got[i] = p.Name + " " + p.Type.Text
			}
			if joined := strings.Join(got, "; "); joined != c.ExpectedParams {
				t.Errorf("ParseParams(%s) reads %q, want %q", c.List, joined, c.ExpectedParams)
			}
		})
	}
	if _, err := gosrc.ParseParams("lv Ctx, c"); err == nil {
		t.Fatal("a parameter without a type was accepted")
	}
}

func TestParseCall(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedFun, ExpectedArgs string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-call.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			call, err := gosrc.ParseCall(c.Expr)
			if err != nil {
				t.Fatal(err)
			}
			if call.Fun != c.ExpectedFun {
				t.Errorf("the callee reads %q, want %q", call.Fun, c.ExpectedFun)
			}
			if got := strings.Join(call.Args, "; "); got != c.ExpectedArgs {
				t.Errorf("the arguments read %q, want %q", got, c.ExpectedArgs)
			}
		})
	}
	if _, err := gosrc.ParseCall("c.Inc"); err == nil {
		t.Fatal("a selector was accepted as a call")
	}
}

func TestParseSelector(t *testing.T) {
	type testCase struct{ Description, Expr, Expected, Ptr, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-selector.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			sel, err := gosrc.ParseSelector(c.Expr)
			if c.ExpectedError != "" {
				if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
					t.Fatalf("ParseSelector answered %v, want a rejection naming %q", err, c.ExpectedError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(append(sel.Path, sel.Sel), "."); got != c.Expected {
				t.Errorf("ParseSelector(%s) reads %s, want %s", c.Expr, got, c.Expected)
			}
			if got := strconv.FormatBool(sel.Ptr); got != c.Ptr {
				t.Errorf("ParseSelector(%s) has Ptr %s, want %s", c.Expr, got, c.Ptr)
			}
		})
	}
}

func TestReplaceIdent(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedText string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/replace-ident.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.ReplaceIdent(c.Expr, "c", "(&b.Left)")
			if err != nil {
				t.Fatal(err)
			}
			if got != c.ExpectedText {
				t.Errorf("ReplaceIdent(%s) = %s, want %s", c.Expr, got, c.ExpectedText)
			}
		})
	}
}

func TestReplaceIdentRejects(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedError string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/replace-ident-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			_, err := gosrc.ReplaceIdent(c.Expr, "c", "(&b.Left)")
			if err == nil || !strings.Contains(err.Error(), c.ExpectedError) {
				t.Fatalf("ReplaceIdent answered %v, want a rejection naming %q", err, c.ExpectedError)
			}
		})
	}
}

func TestParsePrimary(t *testing.T) {
	type testCase struct{ Description, Expr, Name, Rest, Ptr string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-primary.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			p, err := gosrc.ParsePrimary(c.Expr)
			if err != nil {
				t.Fatal(err)
			}
			if p.Name != c.Name || p.Rest != c.Rest || strconv.FormatBool(p.Ptr) != c.Ptr {
				t.Errorf("ParsePrimary(%s) = %+v, want %s, %s, %s", c.Expr, p, c.Name, c.Rest, c.Ptr)
			}
		})
	}
	if _, err := gosrc.ParsePrimary("&b."); err == nil {
		t.Fatal("text that is not an expression was accepted")
	}
}

func TestUsesIdent(t *testing.T) {
	type testCase struct{ Description, Expr, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/uses-ident.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.UsesIdent(c.Expr, "extra")
			if err != nil {
				t.Fatal(err)
			}
			if strconv.FormatBool(got) != c.Expected {
				t.Errorf("UsesIdent(%s) = %v, want %s", c.Expr, got, c.Expected)
			}
		})
	}
	if _, err := gosrc.UsesIdent("&b.", "extra"); err == nil {
		t.Fatal("text that is not an expression was accepted")
	}
}

func TestDeclaredNames(t *testing.T) {
	type testCase struct{ Description, Stmts, ExpectedNames string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/declared-names.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			names, err := gosrc.DeclaredNames(c.Stmts)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(names, ", "); got != c.ExpectedNames {
				t.Errorf("DeclaredNames(%s) = %q, want %q", c.Stmts, got, c.ExpectedNames)
			}
		})
	}
	if _, err := gosrc.DeclaredNames("n :="); err == nil {
		t.Fatal("text that is not a statement was accepted")
	}
}

func TestParseIf(t *testing.T) {
	type testCase struct{ Description, Header, ExpectedVars string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-if.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			f, err := gosrc.ParseIf(c.Header)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(f.Vars, ", "); got != c.ExpectedVars {
				t.Errorf("ParseIf(%s) = %q, want %q", c.Header, got, c.ExpectedVars)
			}
		})
	}
	if _, err := gosrc.ParseIf("x :="); err == nil {
		t.Fatal("text that is not an if header was accepted")
	}
}

func TestParseSwitch(t *testing.T) {
	type testCase struct{ Description, Header, ExpectedVars string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-switch.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			s, err := gosrc.ParseSwitch(c.Header)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(s.Vars, ", "); got != c.ExpectedVars {
				t.Errorf("ParseSwitch(%s) = %q, want %q", c.Header, got, c.ExpectedVars)
			}
		})
	}
	if _, err := gosrc.ParseSwitch("x :="); err == nil {
		t.Fatal("text that is not a switch header was accepted")
	}
}

func TestParseFor(t *testing.T) {
	type testCase struct{ Description, Header, ExpectedVars, ExpectedValue, ExpectedRange string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-for.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			f, err := gosrc.ParseFor(c.Header)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(f.Vars, ", "); got != c.ExpectedVars || f.Value != c.ExpectedValue || f.Range != c.ExpectedRange {
				t.Errorf("ParseFor(%s) = %q, element %q, over %q, want %q, %q, %q", c.Header, got, f.Value, f.Range, c.ExpectedVars, c.ExpectedValue, c.ExpectedRange)
			}
		})
	}
	if _, err := gosrc.ParseFor("x :="); err == nil {
		t.Fatal("text that is not a loop was accepted")
	}
}

func TestHasBranch(t *testing.T) {
	type testCase struct{ Description, Stmts, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/has-branch.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.HasBranch(c.Stmts)
			if err != nil {
				t.Fatal(err)
			}
			if strconv.FormatBool(got) != c.Expected {
				t.Errorf("HasBranch(%s) = %v, want %s", c.Stmts, got, c.Expected)
			}
		})
	}
}

func TestHasReturn(t *testing.T) {
	type testCase struct{ Description, Stmts, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/has-return.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.HasReturn(c.Stmts)
			if err != nil {
				t.Fatal(err)
			}
			if strconv.FormatBool(got) != c.Expected {
				t.Errorf("HasReturn(%s) = %v, want %s", c.Stmts, got, c.Expected)
			}
		})
	}
}

func TestParseStringLiteral(t *testing.T) {
	type testCase struct{ Description, Expr, Value, Literal string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/parse-string-literal.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got, err := gosrc.ParseStringLiteral(c.Expr)
			if got != c.Value || strconv.FormatBool(err == nil) != c.Literal {
				t.Errorf("ParseStringLiteral(%s) = %q, %v, want %q, a literal: %s", c.Expr, got, err, c.Value, c.Literal)
			}
		})
	}
	if _, err := gosrc.ParseStringLiteral("b.Name"); err == nil || err.Error() != "b.Name is not a string literal" {
		t.Fatalf("ParseStringLiteral(b.Name) failed with %v", err)
	}
}

// TestAssumedName checks aliases and names inferred from unloaded import paths.
func TestAssumedName(t *testing.T) {
	type testCase struct{ Description, Import, Name string }
	names := gosrc.NewNames()
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/assumed-name.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			imports, err := gosrc.ParseImports("package p\n\nimport " + c.Import + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if got := names.Name("", imports[0]); got != c.Name {
				t.Errorf("Name of %s = %q, want %q", c.Import, got, c.Name)
			}
		})
	}
}

// TestLoadNames checks declared names, aliases and fallback names after loading.
func TestLoadNames(t *testing.T) {
	type testCase struct{ Description, Import, Name string }
	cases := testcases.Read[testCase](t, "testdata/testcases/load-names.yaml")
	var src strings.Builder
	for _, c := range cases {
		fmt.Fprintf(&src, "import %s\n", c.Import)
	}
	imports, err := gosrc.ParseImports("package p\n\n" + src.String())
	if err != nil {
		t.Fatal(err)
	}
	dir := libModule(t)
	names := gosrc.NewNames()
	if err := names.Load(dir, imports); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		t.Run(c.Description, func(t *testing.T) {
			if got := names.Name(dir, imports[i]); got != c.Name {
				t.Errorf("Name of %s = %q, want %q", c.Import, got, c.Name)
			}
		})
	}
}

// libModule creates a fixture module and returns its directory.
// The fixture/lib package is named helpers and declares the type Color.
func libModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"go.mod": "module fixture\n\ngo 1.26\n", "lib/lib.go": "package helpers\n\ntype Color string\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestNamesLoadEachPathOnce checks that a second Load reuses the recorded
// name for fixture/lib in the same directory. It empties PATH before that
// call, so go list cannot run, and checks that the name remains helpers.
func TestNamesLoadEachPathOnce(t *testing.T) {
	dir := libModule(t)
	imports, err := gosrc.ParseImports("package p\n\nimport \"fixture/lib\"\n")
	if err != nil {
		t.Fatal(err)
	}
	names := gosrc.NewNames()
	if err := names.Load(dir, imports); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	if err := names.Load(dir, imports); err != nil {
		t.Fatalf("the second Load ran go list: %v", err)
	}
	if got := names.Name(dir, imports[0]); got != "helpers" {
		t.Fatalf("Name of fixture/lib = %q, want helpers", got)
	}
}

// TestNamesLoadOutsideAModule checks that Load needs no go list outside a
// module. With PATH empty, it loads imports for a standard package and a
// missing package, then checks their assumed names.
func TestNamesLoadOutsideAModule(t *testing.T) {
	dir := t.TempDir()
	imports, err := gosrc.ParseImports("package p\n\nimport (\n\t\"math/rand/v2\"\n\t\"example.com/missing/v2\"\n)\n")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	names := gosrc.NewNames()
	if err := names.Load(dir, imports); err != nil {
		t.Fatalf("Load outside a module ran go list: %v", err)
	}
	if got := names.Name(dir, imports[0]) + " " + names.Name(dir, imports[1]); got != "rand missing" {
		t.Fatalf("the names are %q, want rand missing", got)
	}
}

// TestImportedUnderlying checks that a type in another package of the module resolves to its underlying type and that a missing type returns an error.
func TestImportedUnderlying(t *testing.T) {
	dir := libModule(t)
	u, err := gosrc.ImportedUnderlying(dir, "fixture/lib", "Color")
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := u.(*types.Basic); !ok || b.Name() != "string" {
		t.Fatalf("the underlying type of Color is %v, want string", u)
	}
	if _, err := gosrc.ImportedUnderlying(dir, "fixture/lib", "Missing"); err == nil {
		t.Fatal("a missing type has an underlying type")
	}
}

// TestParseImports checks the paths and aliases from an import block with
// one plain import and two aliased imports. It also checks that a missing
// package clause causes an error.
func TestParseImports(t *testing.T) {
	src := "package p\n\nimport (\n\t\"fmt\"\n\ttemplgen \"github.com/a-h/templ/generator\"\n\tparser \"github.com/a-h/templ/parser/v2\"\n)\n"
	imports, err := gosrc.ParseImports(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []gosrc.Import{{Path: "fmt"}, {Path: "github.com/a-h/templ/generator", Alias: "templgen"}, {Path: "github.com/a-h/templ/parser/v2", Alias: "parser"}}
	if len(imports) != len(want) {
		t.Fatalf("ParseImports = %v, want %v", imports, want)
	}
	for i := range want {
		if imports[i] != want[i] {
			t.Fatalf("ParseImports = %v, want %v", imports, want)
		}
	}
	if _, err := gosrc.ParseImports("import \"fmt\""); err == nil {
		t.Fatal("a source without a package clause was accepted")
	}
}
