package sugar2

import (
	"fmt"

	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// formPkgName is the sugar's name for the form package in a template.
const formPkgName = "_form"

// checkFormForField checks that a form's for names a field, reached from a template symbol
// through fields, whose type is a struct that embeds form.Form. Anything else is rejected.
func checkFormForField(f template.Form, pkg gosrc.Package, structs formstruct.Structs) error {
	// TODO: I want this check, as well as others similar, to work across packages.
	expr := f.Field()
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr {
		return formFieldError(expr)
	}
	root, ok := f.Scope.Lookup(sel.Path[0])
	if !ok {
		return formFieldError(expr)
	}
	ref, ok := pkg.TypeAt(root.Type, append(sel.Path[1:], sel.Sel)...)
	if !ok || ref.Pointer {
		return formFieldError(expr)
	}
	if _, found := structs.Lookup(ref); !found {
		return formFieldError(expr)
	}
	return nil
}

// formFieldError is the rejection of a form's for that names no form struct field.
func formFieldError(expr string) error {
	return fmt.Errorf("for={ %s }: reference a field whose type is a struct with embedded form.Form", expr)
}
