// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/internal/scenarios"
)

// TestParseType takes five spellings apart: a pointer, a qualified name, a
// predeclared name, a slice and a generic instantiation.
func TestParseType(t *testing.T) {
	tests := []struct {
		text string
		want gosrc.TypeRef
	}{
		{"*counter", gosrc.TypeRef{Text: "*counter", Pointer: true, Name: "counter"}},
		{"live.Ctx", gosrc.TypeRef{Text: "live.Ctx", Pkg: "live", Name: "Ctx"}},
		{"int", gosrc.TypeRef{Text: "int", Name: "int"}},
		{"[]int", gosrc.TypeRef{Text: "[]int"}},
		{"List[T]", gosrc.TypeRef{Text: "List[T]"}},
	}
	for _, tc := range tests {
		got, err := gosrc.ParseType(tc.text)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("ParseType(%q) = %+v, want %+v", tc.text, got, tc.want)
		}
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

// TestParseRecordsMethodsByReceiverType reads the fixture directory: the method on
// the pointer and the one on the value reach the type, while the method in the
// test file, the generic receiver, the plain function and a reference into
// another package find nothing.
func TestParseRecordsMethodsByReceiverType(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg")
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
	pkg, err := gosrc.Parse("testdata/pkg")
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
	const formPath = "github.com/bilus/live-templ/form"
	if !types["Profile"].Embeds(formPath, "Form") {
		t.Fatal("Embeds missed form.Form under the import name f")
	}
	if types["Draft"].Embeds(formPath, "Form") || types["Thermostat"].Embeds(formPath, "Form") {
		t.Fatal("Embeds took a local Form, or no embedded field, for form.Form")
	}
}

// TestParseRecordsATypeWithoutMethods finds a type declared without methods or fields.
func TestParseRecordsATypeWithoutMethods(t *testing.T) {
	pkg, err := gosrc.Parse("testdata/pkg")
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

// TestParseParams reads three lists, and fails on a parameter without a type.
func TestParseParams(t *testing.T) {
	tests := []struct {
		list  string
		names []string
		types []string
	}{
		{"lv Ctx, c *counter", []string{"lv", "c"}, []string{"Ctx", "*counter"}},
		{"a, b int", []string{"a", "b"}, []string{"int", "int"}},
		{"", nil, nil},
	}
	for _, tc := range tests {
		got, err := gosrc.ParseParams(tc.list)
		if err != nil {
			t.Fatalf("ParseParams(%q): %v", tc.list, err)
		}
		if len(got) != len(tc.names) {
			t.Fatalf("ParseParams(%q) = %v, want %v", tc.list, got, tc.names)
		}
		for i := range got {
			if got[i].Name != tc.names[i] || got[i].Type.Text != tc.types[i] {
				t.Fatalf("ParseParams(%q) = %v, want %v %v", tc.list, got, tc.names, tc.types)
			}
		}
	}
	if _, err := gosrc.ParseParams("lv Ctx, c"); err == nil {
		t.Fatal("a parameter without a type was accepted")
	}
}

// | description                       | expr                                      | expectedFun | expectedArgs                            |
// |-----------------------------------+-------------------------------------------+-------------+-----------------------------------------|
// | a method value                    | ~live.On(c.Inc)~                          | ~live.On~   | ~c.Inc~                                 |
// | an argument as written            | ~f(a, b+1)~                               | ~f~         | ~a; b+1~                                |
// | arguments without their spaces    | ~f( a ,  b+1 )~                           | ~f~         | ~a; b+1~                                |
// | a function literal as written     | ~child(lv, pick(func() *C { return x }))~ | ~child~     | ~lv; pick(func() *C { return x })~      |
// | a composite literal as written    | ~f(T{c: 1}, x)~                           | ~f~         | ~T{c: 1}; x~                            |
func TestParseCall(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedFun, ExpectedArgs string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/parse-call.yaml") {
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
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/parse-selector.yaml") {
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

// | description                  | expr          | expectedText                  |
// |------------------------------+---------------+-------------------------------|
// | the operand of a selector    | ~&c.Inner~      | ~&(&b.Left).Inner~              |
// | every use                    | ~c.Items[c.At]~ | ~(&b.Left).Items[(&b.Left).At]~ |
// | a field of that name stays   | ~&c.c~          | ~&(&b.Left).c~                  |
// | a longer identifier stays    | ~&cc.Inner~     | ~&cc.Inner~                     |
func TestReplaceIdent(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedText string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/replace-ident.yaml") {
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

// | description                     | expr                            | expectedError     |
// |---------------------------------+---------------------------------+-------------------|
// | a function literal              | ~func() *L { return &c.Inner }()~ | another meaning   |
// | a composite literal             | ~pick(T{c: 1})~                   | another meaning   |
// | text that is not an expression  | ~&c.~                             | expected selector |
func TestReplaceIdentRejects(t *testing.T) {
	type testCase struct{ Description, Expr, ExpectedError string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/replace-ident-rejects.yaml") {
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
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/parse-primary.yaml") {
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
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/uses-ident.yaml") {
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

func TestParseStringLiteral(t *testing.T) {
	type testCase struct{ Description, Expr, Value, Literal string }
	for _, c := range scenarios.Read[testCase](t, "testdata/scenarios/parse-string-literal.yaml") {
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

// TestParseImports reads a block with a plain path and two aliased ones, checks
// the name each import goes by, and rejects a source without a package clause.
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
	if got := imports[0].Name(); got != "fmt" {
		t.Fatalf("Name of fmt = %q", got)
	}
	if got := imports[1].Name(); got != "templgen" {
		t.Fatalf("Name of the aliased import = %q, want the alias", got)
	}
	if _, err := gosrc.ParseImports("import \"fmt\""); err == nil {
		t.Fatal("a source without a package clause was accepted")
	}
}
