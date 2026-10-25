package sugar2

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/_sugar2/template"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// inputText returns a Text call on the form when the input's value is a tagged form field,
// or false for other values. A field in the form struct without a form tag is an error.
//
//	<form for={ s.Profile }><input name="age" value={ s.Profile.Age }/></form>     s.Profile.Text("age")
//	                                                   ^^^^^^^^^ ^^^                           ^^^^^
//	                                                   the form  the field                     the field's form tag
func inputText(in template.Input, pkg gosrc.Package, structs formstruct.Structs) (string, bool, error) {
	expr := in.Expr()
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || strings.Join(sel.Path, ".") != in.FormFor {
		return "", false, nil
	}
	st, ok := formStruct(in.FormFor, in.Scope, pkg, structs)
	if !ok {
		return "", false, nil
	}
	fd, tagged := st.Fields().ByName(sel.Sel)
	switch {
	case tagged && fd.IsList():
		return "", false, nil // a list's boxes read the field
	case tagged:
		return generateInputText(in.FormFor, fd.InputName), true, nil
	case slices.ContainsFunc(st.Type().Fields(), func(g gosrc.Field) bool { return g.Name == sel.Sel }):
		return "", false, fmt.Errorf("value={ %s }: %s has no form tag, so the form reads no input into it", expr, sel.Sel)
	}
	return "", false, nil
}

// formStruct finds the form struct named by a form's for expression, or returns false if there is none.
func formStruct(expr string, sc *scope.Scope, pkg gosrc.Package, structs formstruct.Structs) (formstruct.Struct, bool) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr {
		return formstruct.Struct{}, false
	}
	root, ok := sc.Lookup(sel.Path[0])
	if !ok {
		return formstruct.Struct{}, false
	}
	ref, ok := pkg.TypeAt(root.Type, append(sel.Path[1:], sel.Sel)...)
	if !ok || ref.Pointer {
		return formstruct.Struct{}, false
	}
	return structs.Lookup(ref)
}
