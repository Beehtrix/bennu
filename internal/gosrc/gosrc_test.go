// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// TestKind checks the kind of each spelling of a type.
func TestKind(t *testing.T) {
	type testCase struct{ Description, Text, Kind string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/kind.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			ref, err := gosrc.ParseType(c.Text)
			if err != nil {
				t.Fatal(err)
			}
			if got := ref.Kind().String(); got != c.Kind {
				t.Errorf("Kind of %s = %s, want %s", c.Text, got, c.Kind)
			}
		})
	}
}

// TestElem checks the element of each spelling of a type, and that an element keeps the path.
func TestElem(t *testing.T) {
	type testCase struct{ Description, Text, Expected string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/elem.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			ref, err := gosrc.ParseType(c.Text)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := ref.Elem()
			if ok != (c.Expected != "") || got.Text != c.Expected {
				t.Errorf("Elem of %s = %q, %v, want %q", c.Text, got.Text, ok, c.Expected)
			}
		})
	}
	colors := gosrc.TypeRef{Text: "[]Color", Path: "fixture/model"}
	if elem, ok := colors.Elem(); !ok || elem.Path != "fixture/model" {
		t.Fatalf("Elem of []Color from fixture/model = %+v, %v, want Color from fixture/model", elem, ok)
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
	unnamed, err := gosrc.ParseParams("Ctx")
	if err != nil {
		t.Fatal(err)
	}
	if got := unnamed[0].String(); got != "Ctx" {
		t.Fatalf("String = %q, want Ctx", got)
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
				got[i] = p.String()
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

// TestTypesSortsByName checks the order of the fixture package's types.
func TestTypesSortsByName(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, typ := range pkg.Types() {
		names = append(names, typ.Name())
	}
	if !slices.IsSorted(names) || !slices.Contains(names, "Thermostat") {
		t.Fatalf("Types gave %v, want the fixture's types sorted by name", names)
	}
}

// TestUnderlying resolves the type of each field of the fixture's samples struct.
func TestUnderlying(t *testing.T) {
	type testCase struct{ Description, Field, Kind, Expected, Path, Error string }
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
	if err != nil {
		t.Fatal(err)
	}
	samples, err := gosrc.ParseType("samples")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/underlying.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			ref, ok := pkg.TypeAt(samples, c.Field)
			if !ok {
				t.Fatalf("samples has no field %s", c.Field)
			}
			got, err := pkg.Underlying(ref)
			if c.Error != "" {
				if err == nil || !strings.Contains(err.Error(), c.Error) {
					t.Fatalf("Underlying(%s) = %q, %v, want an error naming %q", ref.Text, got.Text, err, c.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Kind().String() != c.Kind || c.Expected != "" && got.Text != c.Expected || got.Path != c.Path {
				t.Errorf("Underlying(%s) = %s %q from %q, want %s %q from %q", ref.Text, got.Kind(), got.Text, got.Path, c.Kind, c.Expected, c.Path)
			}
		})
	}
}

// TestTypeAt resolves each path of fields through the scan of the fixture package.
func TestTypeAt(t *testing.T) {
	type testCase struct{ Description, Root, Path, Expected string }
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/type-at.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			root, err := gosrc.ParseType(c.Root)
			if err != nil {
				t.Fatal(err)
			}
			var path []string
			if c.Path != "" {
				path = strings.Split(c.Path, ".")
			}
			got, ok := pkg.TypeAt(root, path...)
			if ok != (c.Expected != "") || got.Text != c.Expected {
				t.Errorf("TypeAt(%s, %s) = %q, %v, want %q", c.Root, c.Path, got.Text, ok, c.Expected)
			}
		})
	}
}

// TestParseRecordsMethodsByReceiverType reads the fixture directory: the method on
// the pointer and the one on the value reach the type, while the method in the
// test file, the generic receiver, the plain function and a reference into
// another package find nothing.
func TestParseRecordsMethodsByReceiverType(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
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
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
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
	fields := types["Profile"].Fields()
	if len(fields) != 3 || fields[0].Name != "Form" || fields[2].Name != "Email" {
		t.Fatalf("Profile's fields are %+v, want Form, Name and Email in order", fields)
	}
	if email := fields[2]; email.Type.Text != "string" || email.Tag.Get("form") != "email" {
		t.Fatalf("Profile's Email is %+v, want a string field tagged email", email)
	}
	thermostat, err := gosrc.ParseType("Thermostat")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pkg.TypeAt(thermostat, "Missing"); ok {
		t.Fatal("TypeAt found Missing on Thermostat")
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
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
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
	var index gosrc.PackageIndex
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/assumed-name.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			imports, err := gosrc.ParseImports("package p\n\nimport " + c.Import + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if got := imports[0].Name(index); got != c.Name {
				t.Errorf("Name of %s = %q, want %q", c.Import, got, c.Name)
			}
		})
	}
}

// TestLoadNames checks declared names, aliases and fallback names after indexing.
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
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n\n"+src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	index := indexOf(t, dir)
	for i, c := range cases {
		t.Run(c.Description, func(t *testing.T) {
			if got := imports[i].Name(index); got != c.Name {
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

// indexOf builds the package index for dir, failing the test if it returns an error.
func indexOf(t *testing.T, dir string) gosrc.PackageIndex {
	t.Helper()
	index, err := gosrc.NewPackageIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	return index
}

// TestPackageIndexNamesWithoutGoList checks that Name uses the index alone.
// After calling NewPackageIndex, it empties PATH to prevent go list from
// running, then checks that fixture/lib is still named helpers.
func TestPackageIndexNamesWithoutGoList(t *testing.T) {
	dir := libModule(t)
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n\nimport \"fixture/lib\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := indexOf(t, dir)
	t.Setenv("PATH", "")
	if got := index.Name("fixture/lib"); got != "helpers" {
		t.Fatalf("Name of fixture/lib = %q, want helpers", got)
	}
}

// TestPackageIndexOutsideAModule checks that NewPackageIndex does not need
// go list outside a module. With PATH empty, it indexes a file that imports
// a standard package and a missing package, then checks their assumed names.
func TestPackageIndexOutsideAModule(t *testing.T) {
	dir := t.TempDir()
	src := "package p\n\nimport (\n\t\"math/rand/v2\"\n\t\"example.com/missing/v2\"\n)\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	index, err := gosrc.NewPackageIndex(dir)
	if err != nil {
		t.Fatalf("NewPackageIndex outside a module ran go list: %v", err)
	}
	if got := index.Name("math/rand/v2") + " " + index.Name("example.com/missing/v2"); got != "rand missing" {
		t.Fatalf("the names are %q, want rand missing", got)
	}
}

// TestPackageIndexParsesAnImportedPackage checks that the index reads an
// imported package's name and types from source. It also checks that a
// package that failed to load has no source.
func TestPackageIndexParsesAnImportedPackage(t *testing.T) {
	dir := libModule(t)
	src := "package p\n\nimport (\n\t\"fixture/lib\"\n\t\"example.com/missing/v2\"\n)\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	index := indexOf(t, dir)
	lib, err := index.Package("fixture/lib")
	if err != nil {
		t.Fatal(err)
	}
	color, err := lib.Underlying(gosrc.TypeRef{Name: "Color"})
	if err != nil {
		t.Fatal(err)
	}
	if lib.Name() != "helpers" || color.Text != "string" {
		t.Fatalf("fixture/lib is named %q, and its Color has the underlying type %q, want helpers and string", lib.Name(), color.Text)
	}
	if _, err := index.Package("example.com/missing/v2"); err == nil {
		t.Fatal("a package that failed to load has a source")
	}
}

// TestPackageIndexFollowsAChainIntoAThirdPackage checks a named type whose
// underlying type belongs to a package the directory does not itself import.
func TestPackageIndexFollowsAChainIntoAThirdPackage(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":         "module fixture\n\ngo 1.26\n",
		"model/model.go": "package model\n\nimport \"fixture/other\"\n\ntype Tone other.Shade\n",
		"other/other.go": "package other\n\ntype Shade string\n",
		"p.go":           "package p\n\nimport \"fixture/model\"\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	index := indexOf(t, dir)
	model, err := index.Package("fixture/model")
	if err != nil {
		t.Fatal(err)
	}
	tone, err := model.Underlying(gosrc.TypeRef{Name: "Tone"})
	if err != nil {
		t.Fatal(err)
	}
	if tone.Text != "string" || tone.Path != "fixture/other" {
		t.Fatalf("Tone resolves to %q from %q, want string from fixture/other", tone.Text, tone.Path)
	}
}

// TestParseReadsThePackageName checks that the fixture package's name comes
// from its package clause.
func TestParseReadsThePackageName(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg", indexOf(t, "testdata/pkg"))
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Name() != "pkg" {
		t.Fatalf("Name = %q, want pkg", pkg.Name())
	}
}

// TestParseReadsThePackagePath checks the import paths that Parse records
// in a package and its references, both inside and outside a module.
func TestParseReadsThePackagePath(t *testing.T) {
	src := "package p\n\nimport \"fixture/lib\"\n\ntype S struct {\n\tPick helpers.Color\n\tN    int\n}\n"
	dir := libModule(t)
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg, err := gosrc.Parse(dir, indexOf(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	s := gosrc.TypeRef{Name: "S"}
	pick, _ := pkg.TypeAt(s, "Pick")
	n, _ := pkg.TypeAt(s, "N")
	if pkg.Path != "fixture" || pick.Path != "fixture/lib" || n.Path != "fixture" {
		t.Fatalf("the paths are %q, %q and %q, want fixture, fixture/lib and fixture", pkg.Path, pick.Path, n.Path)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "p.go"), []byte("package p\n\ntype S struct{ N int }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if pkg, err = gosrc.Parse(outside, indexOf(t, outside)); err != nil {
		t.Fatal(err)
	}
	if n, _ := pkg.TypeAt(s, "N"); pkg.Path != "" || n.Path != "" {
		t.Fatalf("outside a module the paths are %q and %q, want none", pkg.Path, n.Path)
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
