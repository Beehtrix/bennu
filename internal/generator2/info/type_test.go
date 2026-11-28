package info_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/bilus/bennu/internal/generator2/info"
)

// kindOf names the variant of the type, example: info.Pointer.
func kindOf(t info.Type) string {
	return fmt.Sprintf("%T", t)
}

func TestType(t *testing.T) {
	const state = "package page\n\ntype Counter struct {\n\tCount int\n\tNext  *Counter\n}\n\ntype Ptr = *Counter\n"
	page := func(imports, params string) string {
		return "package page\n\nimport " + imports + "\n\ntempl page(" + params + ") {\n\t<p>{ c.Count }</p>\n\t<p>{ c.Next }</p>\n}\n"
	}
	const bennu = `"github.com/bilus/bennu"`
	cases := []struct {
		name  string
		templ string
		param int // the index of the parameter whose type the case reads
		text  string
		kind  string
		ctx   bool
	}{
		{name: "the runtime's Ctx", templ: page(bennu, "lv bennu.Ctx, c *Counter"), param: 0, text: "bennu.Ctx", kind: "info.NonPointer", ctx: true},
		{name: "the runtime's Ctx under another import name", templ: page("b "+bennu, "lv b.Ctx, c *Counter"), param: 0, text: "b.Ctx", kind: "info.NonPointer", ctx: true},
		{name: "a pointer to a type of the package", templ: page(bennu, "lv bennu.Ctx, c *Counter"), param: 1, text: "*Counter", kind: "info.Pointer"},
		{name: "an alias of a pointer", templ: page(bennu, "lv bennu.Ctx, c Ptr"), param: 1, text: "Ptr", kind: "info.Pointer"},
		{name: "a basic type", templ: page(bennu, "lv bennu.Ctx, c *Counter, n int"), param: 2, text: "int", kind: "info.NonPointer"},
		{name: "a slice", templ: page(bennu, "lv bennu.Ctx, c *Counter, n []int"), param: 2, text: "[]int", kind: "info.NonPointer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{"state.go": state, "page.templ": c.templ})
			tmpl, ok := p.LookupTemplate(firstTemplate(t, p))
			if !ok {
				t.Fatal("the package does not know the template")
			}
			got := tmpl.Decl().Params()[c.param].Type()
			if got.String() != c.text || kindOf(got) != c.kind || got.IsRuntimeCtx() != c.ctx {
				t.Errorf("got %q, %s, Ctx %v; want %q, %s, Ctx %v", got.String(), kindOf(got), got.IsRuntimeCtx(), c.text, c.kind, c.ctx)
			}
		})
	}
}

func TestType_OfAnExpression(t *testing.T) {
	p := firstPackage(t, map[string]string{
		"state.go":   "package page\n\ntype Counter struct {\n\tCount int\n\tNext  *Counter\n}\n",
		"page.templ": "package page\n\ntempl view(c *Counter) {\n\t<p>{ c.Next }</p>\n}\n",
	})
	e, ok := p.LookupExpression(firstTextExpression(t, firstTemplate(t, p).Children))
	if !ok {
		t.Fatal("the package does not know the expression")
	}
	if got := e.Type(); got.String() != "*Counter" || kindOf(got) != "info.Pointer" || got.IsRuntimeCtx() {
		t.Errorf("got %q, %s, Ctx %v; want *Counter, info.Pointer, no Ctx", got.String(), kindOf(got), got.IsRuntimeCtx())
	}
}

func TestType_OfAHandler(t *testing.T) {
	const state = "package page\n\nimport \"github.com/bilus/bennu\"\n\ntype Counter struct{ Count int }\n\nfunc (c *Counter) Inc(lv bennu.Ctx) {}\n"
	cases := []struct {
		name    string
		handler string
		text    string
		kind    string
	}{
		{name: "a call without a value", handler: "c.Inc(lv)", text: "()", kind: "info.Void"},
		{name: "a method", handler: "c.Inc", text: "func(lv github.com/bilus/bennu.Ctx)", kind: "info.NonPointer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": "package page\n\nimport \"github.com/bilus/bennu\"\n\ntempl page(lv bennu.Ctx, c *Counter) {\n\t<button phx-click={ " + c.handler + " }>+</button>\n}\n",
			})
			attr := firstExpressionAttribute(t, firstTemplate(t, p).Children)
			e, ok := p.LookupExpression(&attr.Expression)
			if !ok {
				t.Fatal("the package does not know the expression")
			}
			if got := e.Type(); got.String() != c.text || kindOf(got) != c.kind {
				t.Errorf("got %q, %s; want %q, %s", got.String(), kindOf(got), c.text, c.kind)
			}
		})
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
		name     string
		expr     string
		stringer bool
	}{
		{name: "a type of another package with String", expr: "s.At", stringer: true},
		{name: "a pointer to it", expr: "s.AtPtr", stringer: true},
		{name: "a struct with String", expr: "s.Value", stringer: true},
		{name: "a pointer to a struct with String", expr: "s.ValuePtr", stringer: true},
		{name: "a struct whose String has a pointer receiver", expr: "s.Ptr"},
		{name: "a pointer whose String has a pointer receiver", expr: "s.PtrPtr", stringer: true},
		{name: "a defined number with String", expr: "s.Color", stringer: true},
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
			e, ok := p.LookupExpression(firstTextExpression(t, firstTemplate(t, p).Children))
			if !ok {
				t.Fatal("the package does not know the expression")
			}
			if got := e.Type().IsStringer(); got != c.stringer {
				t.Errorf("IsStringer is %v for %s of the type %s, want %v", got, c.expr, e.Type(), c.stringer)
			}
		})
	}
}

func TestType_Zero(t *testing.T) {
	cases := []struct {
		name string
		typ  info.Type
		text string
		kind string
	}{
		{name: "a zero Param's type", typ: info.Param{}.Type(), kind: "info.NonPointer"},
		{name: "a zero Expression's type", typ: info.Expression{}.Type(), kind: "info.NonPointer"},
		{name: "a zero NonPointer", typ: info.NonPointer{}, kind: "info.NonPointer"},
		{name: "a zero Pointer", typ: info.Pointer{}, kind: "info.Pointer"},
		{name: "a zero Pointer's element", typ: info.Pointer{}.Elem(), kind: "info.NonPointer"},
		{name: "a Void", typ: info.Void{}, text: "()", kind: "info.Void"},
		{name: "a zero Tuple", typ: info.Tuple{}, kind: "info.Tuple"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.typ == nil {
				t.Fatal("the type is nil")
			}
			if c.typ.String() != c.text || kindOf(c.typ) != c.kind || c.typ.IsRuntimeCtx() || c.typ.IsStringer() {
				t.Errorf("got %q, %s, Ctx %v, Stringer %v; want %q, %s, neither", c.typ.String(), kindOf(c.typ), c.typ.IsRuntimeCtx(), c.typ.IsStringer(), c.text, c.kind)
			}
		})
	}
}

func TestPointer_Elem(t *testing.T) {
	const state = "package page\n\ntype Counter struct{ Count int }\n\ntype Ptr = *Counter\n"
	cases := []struct {
		name   string
		params string
		elem   string
		kind   string // the variant of the element
	}{
		{name: "a pointer", params: "c *Counter", elem: "Counter", kind: "info.NonPointer"},
		{name: "a pointer to a pointer", params: "c **Counter", elem: "*Counter", kind: "info.Pointer"},
		{name: "an alias of a pointer", params: "c Ptr", elem: "page.Counter", kind: "info.NonPointer"},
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
			ptr, ok := tmpl.Decl().Params()[0].Type().(info.Pointer)
			if !ok {
				t.Fatalf("the type %s is no Pointer", tmpl.Decl().Params()[0].Type())
			}
			if elem := ptr.Elem(); elem.String() != c.elem || kindOf(elem) != c.kind {
				t.Errorf("got the element %q, %s; want %q, %s", elem.String(), kindOf(elem), c.elem, c.kind)
			}
		})
	}
}

func TestTuple(t *testing.T) {
	const state = `package page

type Name struct{}

func title() string { return "" }

func titleOrError() (string, error) { return "", nil }

func nameOrError() (*Name, error) { return nil, nil }

func three() (int, error, error) { return 0, nil, nil }
`
	cases := []struct {
		name  string
		expr  string
		text  string
		kind  string
		parts []string // each part's variant and text, empty for a type that is no Tuple
	}{
		{name: "a call with one result", expr: "title()", text: "string", kind: "info.NonPointer"},
		{name: "a value and an error", expr: "titleOrError()", text: "(string, error)", kind: "info.Tuple", parts: []string{"info.NonPointer string", "info.NonPointer error"}},
		{name: "a pointer and an error", expr: "nameOrError()", text: "(*Name, error)", kind: "info.Tuple", parts: []string{"info.Pointer *Name", "info.NonPointer error"}},
		{name: "three results", expr: "three()", text: "(int, error, error)", kind: "info.Tuple", parts: []string{"info.NonPointer int", "info.NonPointer error", "info.NonPointer error"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := firstPackage(t, map[string]string{
				"state.go":   state,
				"page.templ": "package page\n\ntempl view() {\n\t<p>{ " + c.expr + " }</p>\n}\n",
			})
			e, ok := p.LookupExpression(firstTextExpression(t, firstTemplate(t, p).Children))
			if !ok {
				t.Fatal("the package does not know the expression")
			}
			got := e.Type()
			if got.String() != c.text || kindOf(got) != c.kind || got.IsStringer() || got.IsRuntimeCtx() {
				t.Fatalf("got %q, %s, Stringer %v, Ctx %v; want %q, %s, neither", got.String(), kindOf(got), got.IsStringer(), got.IsRuntimeCtx(), c.text, c.kind)
			}
			var parts []string
			if tuple, ok := got.(info.Tuple); ok {
				for i := range tuple.Len() {
					parts = append(parts, kindOf(tuple.At(i))+" "+tuple.At(i).String())
				}
			}
			if !slices.Equal(parts, c.parts) {
				t.Errorf("got the parts %q, want %q", parts, c.parts)
			}
		})
	}
}

func TestTuple_At_OutOfRange(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("At(0) of a zero Tuple did not panic")
		}
	}()
	info.Tuple{}.At(0)
}
