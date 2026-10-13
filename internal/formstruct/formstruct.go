// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package formstruct reads the form.Form structs.
package formstruct

import "github.com/bilus/bennu/internal/gosrc"

// ImportPath is the import path of the form package.
const ImportPath = "github.com/bilus/bennu/form"

// IsFormStruct reports whether the type embeds form.Form by value.
func IsFormStruct(t gosrc.Type) bool { return t.Embeds(ImportPath, "Form") }

// Read returns the package's form structs, each checked by forminfo's rules.
func Read(pkg gosrc.Package) (Structs, error) {
	byName := map[string]Struct{}
	for _, t := range pkg.Types() {
		if !IsFormStruct(t) {
			continue
		}
		s, err := readStruct(pkg, t)
		if err != nil {
			return Structs{}, err
		}
		byName[t.Name()] = s
	}
	return newStructs(pkg, byName), nil
}
