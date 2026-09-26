// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc_test

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/gosrc/internal/methodcases"
)

// TestDeclaringTypeMatchesTheRuntime names each method value's receiver
// twice: through =component.NewMethodFromFunc= and through =DeclaringType=. An
// empty static name marks a case the scan cannot tell, where livegen keeps the
// selected type.
func TestDeclaringTypeMatchesTheRuntime(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases")
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct {
		description string
		selected    string // the state's type, as a template writes it
		method      string
		value       any    // the method value, as live.On gets it
		runtime     string // the receiver type the runtime names
		static      string // the one DeclaringType names, empty when the scan cannot tell
	}
	for _, c := range []testCase{
		{"a pointer method", "*Plain", "Inc", (&methodcases.Plain{}).Inc, "Plain", "Plain"},
		{"a value method", "*Value", "Get", methodcases.Value{}.Get, "Value", "Value"},
		{"promoted from a field by value", "*Outer", "Clear", (&methodcases.Outer{}).Clear, "Base", "Base"},
		{"promoted from a field by pointer", "*OuterPtr", "Clear", (&methodcases.OuterPtr{Base: &methodcases.Base{}}).Clear, "Base", "Base"},
		{"promoted two levels down", "*Deep", "Clear", (&methodcases.Deep{}).Clear, "Base", "Base"},
		{"a method that hides the promoted one", "*Shadow", "Clear", (&methodcases.Shadow{}).Clear, "Shadow", "Shadow"},
		{"a named integer", "*Count", "Inc", new(methodcases.Count).Inc, "Count", "Count"},
		{"an embedded interface", "*Holder", "Do", methodcases.Holder{Doer: methodcases.Impl{}}.Do, "Doer", "Doer"},
		{"a generic type", "*Box[int]", "Inc", (&methodcases.Box[int]{}).Inc, "Box", ""},
		{"a type embedded from another package", "*Wrapped", "Clear", (&methodcases.Wrapped{}).Clear, "Base", ""},
	} {
		t.Run(c.description, func(t *testing.T) {
			m, err := component.NewMethodFromFunc(component.NoID(), runtime.FuncForPC(reflect.ValueOf(c.value).Pointer()).Name())
			if err != nil {
				t.Fatal(err)
			}
			if m.Type != c.runtime {
				t.Errorf("the runtime names %s, want %s", m.Type, c.runtime)
			}
			selected, err := gosrc.ParseType(c.selected)
			if err != nil {
				t.Fatal(err)
			}
			static := ""
			if decl, ok := pkg.DeclaringType(selected, c.method); ok {
				static = decl.Name
			}
			if static != c.static {
				t.Errorf("DeclaringType names %q, want %q", static, c.static)
			}
		})
	}
}

// TestDeclaringTypeRejects covers what Go's selector rules forbid or hide: two
// methods at one depth, a field that hides a promoted method, and a method no
// type declares.
func TestDeclaringTypeRejects(t *testing.T) {
	pkg, err := gosrc.Parse("internal/methodcases")
	if err != nil {
		t.Fatal(err)
	}
	type testCase struct{ description, selected, method string }
	for _, c := range []testCase{
		{"two methods at one depth", "*Twice", "Clear"},
		{"a field hides the method", "*Named", "Clear"},
		{"no such method", "*Plain", "Missing"},
	} {
		t.Run(c.description, func(t *testing.T) {
			selected, err := gosrc.ParseType(c.selected)
			if err != nil {
				t.Fatal(err)
			}
			if decl, ok := pkg.DeclaringType(selected, c.method); ok {
				t.Fatalf("DeclaringType named %s, want no type", decl.Name)
			}
		})
	}
}
