// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/gosrc/internal/methodcases"
	"github.com/bilus/bennu/internal/target"
	"github.com/bilus/bennu/internal/testcases"
)

// TestDeclaringTypeMatchesTheRuntime checks both names for the receiver of each method value.
func TestDeclaringTypeMatchesTheRuntime(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases", indexOf(t, "internal/methodcases"))
	if err != nil {
		t.Fatal(err)
	}
	// values holds the method value of each test case, by selected type and method.
	values := map[string]any{
		"*Plain.Inc":      (&methodcases.Plain{}).Inc,
		"*Value.Get":      methodcases.Value{}.Get,
		"*Outer.Clear":    (&methodcases.Outer{}).Clear,
		"*OuterPtr.Clear": (&methodcases.OuterPtr{Base: &methodcases.Base{}}).Clear,
		"*Deep.Clear":     (&methodcases.Deep{}).Clear,
		"*Shadow.Clear":   (&methodcases.Shadow{}).Clear,
		"*Count.Inc":      new(methodcases.Count).Inc,
		"*Holder.Do":      methodcases.Holder{Doer: methodcases.Impl{}}.Do,
		"*Box[int].Inc":   (&methodcases.Box[int]{}).Inc,
		"*Wrapped.Clear":  (&methodcases.Wrapped{}).Clear,
	}
	type testCase struct{ Description, Selected, Method, Runtime, Static string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/declaring-type.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			value, ok := values[c.Selected+"."+c.Method]
			if !ok {
				t.Fatalf("no method value for %s.%s", c.Selected, c.Method)
			}
			m, err := target.NewMethodFromFunc(target.View(), runtime.FuncForPC(reflect.ValueOf(value).Pointer()).Name())
			if err != nil {
				t.Fatal(err)
			}
			if m.BaseType.String() != c.Runtime {
				t.Errorf("the runtime names %s, want %s", m.BaseType, c.Runtime)
			}
			selected, err := gosrc.ParseType(c.Selected)
			if err != nil {
				t.Fatal(err)
			}
			static := ""
			if decl, ok := pkg.DeclaringType(selected, c.Method); ok {
				static = decl.Name
			}
			if static != c.Static {
				t.Errorf("DeclaringType names %q, want %q", static, c.Static)
			}
		})
	}
}

// TestDeclaringTypeRejects checks that DeclaringType names no type for each test case.
func TestDeclaringTypeRejects(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases", indexOf(t, "internal/methodcases"))
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct{ Description, Selected, Method string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/declaring-type-rejects.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			selected, err := gosrc.ParseType(c.Selected)
			if err != nil {
				t.Fatal(err)
			}
			if decl, ok := pkg.DeclaringType(selected, c.Method); ok {
				t.Fatalf("DeclaringType named %s, want no type", decl.Name)
			}
		})
	}
}
