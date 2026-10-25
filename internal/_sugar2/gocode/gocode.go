// Package gocode provides type information about the scanned package.
package gocode

import (
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// TypeInfo stores a package scan together with its form structs.
type TypeInfo struct {
	pkg     gosrc.Package
	structs formstruct.Structs
}

// New creates a TypeInfo from a package scan and its form structs.
func New(pkg gosrc.Package, structs formstruct.Structs) TypeInfo {
	return TypeInfo{pkg: pkg, structs: structs}
}

// At follows fields starting at root and returns the resulting type if it is declared in the package.
func (ti TypeInfo) At(root gosrc.TypeRef, fields ...string) (Type, bool) {
	ref, ok := ti.pkg.TypeAt(root, fields...)
	if !ok {
		return Type{}, false
	}
	decl, ok := ti.pkg.Type(ref)
	if !ok {
		return Type{}, false
	}
	return Type{ref: ref, decl: decl, structs: ti.structs}, true
}

// Type represents a package-declared type found by following a template symbol.
type Type struct {
	ref     gosrc.TypeRef
	decl    gosrc.Type
	structs formstruct.Structs
}

// Pointer reports whether following the fields leads to a pointer to this type.
func (t Type) Pointer() bool { return t.ref.Pointer }

// Method looks up the signature of a method on this type.
func (t Type) Method(name string) (gosrc.Signature, bool) { return t.decl.Method(name) }

// FormStruct returns this type as a form struct, returning false if it does not embed form.Form.
func (t Type) FormStruct() (formstruct.Struct, bool) { return t.structs.Lookup(t.ref) }
