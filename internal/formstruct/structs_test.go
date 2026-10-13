// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package formstruct_test

import (
	"testing"

	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// TestLookupFindsAFormStruct checks Lookup by name and through a pointer, and four misses.
func TestLookupFindsAFormStruct(t *testing.T) {
	structs, err := formstruct.Read(parse(t, "internal/fixture"))
	if err != nil {
		t.Fatal(err)
	}
	s, ok := structs.Lookup(gosrc.TypeRef{Text: "Every", Name: "Every"})
	if !ok || s.Type().Name() != "Every" || len(s.Fields()) != 19 {
		t.Fatalf("Lookup gave %v, %v for Every", s, ok)
	}
	if _, ok := structs.Lookup(gosrc.TypeRef{Text: "*Every", Pointer: true, Name: "Every"}); !ok {
		t.Fatal("a pointer reference did not find Every")
	}
	if _, ok := structs.Lookup(gosrc.TypeRef{Text: "Plain", Name: "Plain"}); ok {
		t.Fatal("Plain, which embeds no form.Form, was found")
	}
	if _, ok := structs.Lookup(gosrc.TypeRef{Text: "model.Tone", Pkg: "model", Name: "Tone"}); ok {
		t.Fatal("a qualified name found a form struct")
	}
	if _, ok := structs.Lookup(gosrc.TypeRef{Text: "Missing", Name: "Missing"}); ok {
		t.Fatal("an undeclared name found a form struct")
	}
	if _, ok := (formstruct.Structs{}).Lookup(gosrc.TypeRef{Text: "Every", Name: "Every"}); ok {
		t.Fatal("a zero Structs found a form struct")
	}
}
