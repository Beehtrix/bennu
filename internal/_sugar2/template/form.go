package template

import (
	"fmt"

	"github.com/bilus/bennu/internal/_sugar2/form"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// checkForm accepts a form's for expression only if it follows fields from a template symbol
// to a field whose type is a struct embedding form.Form. It rejects every other case.
//
//	<form for={ s.Profile }>
//	            ^ ^^^^^^^
//	            | the field, whose type must be a struct that embeds form.Form
//	            a template symbol, resolved in the scope
func (t *Template) checkForm(f form.Form) error {
	if _, ok := t.formStruct(f.ForField()); !ok {
		return fmt.Errorf("for={ %s }: reference a field whose type is a struct with embedded form.Form", f.ForField())
	}
	return nil
}

// formStruct finds the form struct named by a form's for expression, or returns false if there is none.
func (t *Template) formStruct(expr string) (formstruct.Struct, bool) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr {
		return formstruct.Struct{}, false
	}
	root, ok := t.scope.Lookup(sel.Path[0])
	if !ok {
		return formstruct.Struct{}, false
	}
	typ, ok := t.info.At(root.Type, append(sel.Path[1:], sel.Sel)...)
	if !ok || typ.Pointer() {
		return formstruct.Struct{}, false
	}
	return typ.FormStruct()
}
