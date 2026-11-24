package info_test

import (
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

func TestType(t *testing.T) {
	const state = "package page\n\ntype Counter struct {\n\tCount int\n\tNext  *Counter\n}\n\ntype Ptr = *Counter\n"
	page := func(imports, params string) string {
		return "package page\n\nimport " + imports + "\n\ntempl page(" + params + ") {\n\t<p>{ c.Count }</p>\n\t<p>{ c.Next }</p>\n}\n"
	}
	const bennu = `"github.com/bilus/bennu"`
	cases := []struct {
		name    string
		templ   string
		param   int // the index of the parameter whose type the case reads
		text    string
		pointer bool
		ctx     bool
	}{
		{name: "the runtime's Ctx", templ: page(bennu, "lv bennu.Ctx, c *Counter"), param: 0, text: "bennu.Ctx", ctx: true},
		{name: "the runtime's Ctx under another import name", templ: page("b "+bennu, "lv b.Ctx, c *Counter"), param: 0, text: "b.Ctx", ctx: true},
		{name: "a pointer to a type of the package", templ: page(bennu, "lv bennu.Ctx, c *Counter"), param: 1, text: "*Counter", pointer: true},
		{name: "an alias of a pointer", templ: page(bennu, "lv bennu.Ctx, c Ptr"), param: 1, text: "Ptr", pointer: true},
		{name: "a basic type", templ: page(bennu, "lv bennu.Ctx, c *Counter, n int"), param: 2, text: "int"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": c.templ})
			tmpl, ok := p.LookupTemplate(firstTemplate(t, p))
			if !ok {
				t.Fatal("the package does not know the template")
			}
			got := tmpl.Decl().Params()[c.param].Type()
			if got.String() != c.text || got.IsPointer() != c.pointer || got.IsRuntimeCtx() != c.ctx {
				t.Errorf("got %q, pointer %v, Ctx %v; want %q, pointer %v, Ctx %v", got.String(), got.IsPointer(), got.IsRuntimeCtx(), c.text, c.pointer, c.ctx)
			}
		})
	}
}

func TestType_OfAnExpression(t *testing.T) {
	p := firstPackage(t, map[string]string{
		"state.go":   "package page\n\ntype Counter struct {\n\tCount int\n\tNext  *Counter\n}\n",
		"page.templ": "package page\n\ntempl view(c *Counter) {\n\t<p>{ c.Next }</p>\n}\n",
	})
	e, ok := p.LookupExpression(firstTextExpression(firstTemplate(t, p).Children))
	if !ok {
		t.Fatal("the package does not know the expression")
	}
	if got := e.Type(); got.String() != "*Counter" || !got.IsPointer() || got.IsRuntimeCtx() {
		t.Errorf("got %q, pointer %v, Ctx %v; want *Counter, a pointer, no Ctx", got.String(), got.IsPointer(), got.IsRuntimeCtx())
	}
}

func TestType_IsStringer(t *testing.T) {
	const state = `package page

import "time"

type Value struct{}

func (Value) String() string { return "" }

type Ptr struct{}

func (*Ptr) String() string { return "" }

type Color int

func (Color) String() string { return "" }

type Other struct{}

func (Other) String() int { return 0 }

type State struct {
	At       time.Time
	AtPtr    *time.Time
	Value    Value
	ValuePtr *Value
	Ptr      Ptr
	PtrPtr   *Ptr
	Color    Color
	Other    Other
	Count    int
	CountPtr *int
}
`
	cases := []struct {
		name string
		expr string
		want bool
	}{
		{name: "a type of another package with String", expr: "s.At", want: true},
		{name: "a pointer to it", expr: "s.AtPtr", want: true},
		{name: "a struct with String", expr: "s.Value", want: true},
		{name: "a pointer to a struct with String", expr: "s.ValuePtr", want: true},
		{name: "a struct whose String has a pointer receiver", expr: "s.Ptr"},
		{name: "a pointer whose String has a pointer receiver", expr: "s.PtrPtr", want: true},
		{name: "a defined number with String", expr: "s.Color", want: true},
		{name: "a String method with another result", expr: "s.Other"},
		{name: "a basic type", expr: "s.Count"},
		{name: "a pointer to a basic type", expr: "s.CountPtr"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": "package page\n\ntempl view(s *State) {\n\t<p>{ " + c.expr + " }</p>\n}\n",
			})
			e, ok := p.LookupExpression(firstTextExpression(firstTemplate(t, p).Children))
			if !ok {
				t.Fatal("the package does not know the expression")
			}
			if got := e.Type().IsStringer(); got != c.want {
				t.Errorf("IsStringer is %v for %s of the type %s, want %v", got, c.expr, e.Type(), c.want)
			}
		})
	}
}

func TestType_Zero(t *testing.T) {
	var zero info.Type
	if zero.String() != "" || zero.IsPointer() || zero.IsRuntimeCtx() || zero.IsStringer() {
		t.Errorf("the zero Type is %q, pointer %v, Ctx %v, Stringer %v", zero.String(), zero.IsPointer(), zero.IsRuntimeCtx(), zero.IsStringer())
	}
}

func TestType_Elem(t *testing.T) {
	const state = "package page\n\ntype Counter struct{ Count int }\n\ntype Ptr = *Counter\n"
	cases := []struct {
		name   string
		params string
		elem   string // empty for a type that is no pointer
	}{
		{name: "a pointer", params: "c *Counter", elem: "Counter"},
		{name: "a pointer to a pointer", params: "c **Counter", elem: "*Counter"},
		{name: "an alias of a pointer", params: "c Ptr", elem: "page.Counter"},
		{name: "a type that is no pointer", params: "c Counter"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": "package page\n\ntempl view(" + c.params + ") {\n\t<p>x</p>\n}\n",
			})
			tmpl, ok := p.LookupTemplate(firstTemplate(t, p))
			if !ok {
				t.Fatal("the package does not know the template")
			}
			elem, ok := tmpl.Decl().Params()[0].Type().Elem()
			if ok != (c.elem != "") || elem.String() != c.elem {
				t.Errorf("got the element %q, %v; want %q", elem.String(), ok, c.elem)
			}
		})
	}
}
