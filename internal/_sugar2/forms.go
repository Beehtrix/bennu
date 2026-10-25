package sugar2

import (
	"fmt"

	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// formPkgName names the form package in templates rewritten by the sugar.
const formPkgName = "_form"

// checkFormForField requires a form's for to name a field reached through fields from a template
// symbol. The field must have a struct type that embeds form.Form; all other cases are rejected.
//
//	<form for={ s.Profile }>
//	            ^ ^^^^^^^
//	            | the field, whose type must be a struct that embeds form.Form
//	            a template symbol, resolved in the scope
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

// formFieldError reports that a form's for does not name a form struct field.
func formFieldError(expr string) error {
	return fmt.Errorf("for={ %s }: reference a field whose type is a struct with embedded form.Form", expr)
}
