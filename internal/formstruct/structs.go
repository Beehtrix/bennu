// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package formstruct

import "github.com/bilus/bennu/internal/gosrc"

// Structs is a scanned package's form structs, each checked by forminfo's rules.
type Structs struct {
	pkg    gosrc.Package
	byName map[string]Struct
}

func newStructs(pkg gosrc.Package, byName map[string]Struct) Structs {
	return Structs{pkg: pkg, byName: byName}
}

// Lookup returns the form struct named by the reference, as Package.Type finds a type.
func (ss Structs) Lookup(ref gosrc.TypeRef) (Struct, bool) {
	t, ok := ss.pkg.Type(ref)
	if !ok {
		return Struct{}, false
	}
	s, ok := ss.byName[t.Name()]
	return s, ok
}
