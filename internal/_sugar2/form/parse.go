package form

import (
	"fmt"
	"slices"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/_sugar2/gocode"
	"github.com/bilus/bennu/internal/_sugar2/scope"
	"github.com/bilus/bennu/internal/formstruct"
	"github.com/bilus/bennu/internal/gosrc"
)

// Parse returns the element's form, or false unless it is a form element with a for expression.
// That expression must select fields starting at a template symbol and end at a struct field whose type embeds form.Form.
// Other for expressions cause an error. The form gets a new scope under sc.
//
//	<form for={ s.Profile }>
//	            ^ ^^^^^^^
//	            | the field, whose type must be a struct that embeds form.Form
//	            a template symbol, resolved in the scope
func Parse(e *parser.Element, sc *scope.Scope, info gocode.TypeInfo) (Form, bool, error) {
	f, ok := find(e)
	if !ok {
		return Form{}, false, nil
	}
	if _, ok := formStruct(f.ForField(), sc, info); !ok {
		return Form{}, false, fmt.Errorf("for={ %s }: reference a field whose type is a struct with embedded form.Form", f.ForField())
	}
	f.Scope = scope.NewForm(sc, f.ForField())
	return f, true, nil
}

// formStruct finds the form struct named by a form's for expression, or returns false if there is none.
func formStruct(expr string, sc *scope.Scope, info gocode.TypeInfo) (formstruct.Struct, bool) {
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr {
		return formstruct.Struct{}, false
	}
	root, ok := sc.Lookup(sel.Path[0])
	if !ok {
		return formstruct.Struct{}, false
	}
	typ, ok := info.At(root.Type, append(sel.Path[1:], sel.Sel)...)
	if !ok || typ.Pointer() {
		return formstruct.Struct{}, false
	}
	return typ.FormStruct()
}

// ParseInputs uses the scope to find the innermost enclosing form and returns the element's text inputs
// whose values refer to that form's tagged fields. Outside a form, it returns no inputs. Each value
// referring to a field in the form struct that has no form tag causes an error.
func ParseInputs(e *parser.Element, sc *scope.Scope, info gocode.TypeInfo) ([]Input, []error) {
	formFor, ok := sc.Form()
	if !ok {
		return nil, nil
	}
	var inputs []Input
	var errs []error
	for _, in := range findInputs(e) {
		site, ok, err := in.parse(sc, info, formFor)
		if err != nil {
			errs = append(errs, err)
		} else if ok {
			inputs = append(inputs, site)
		}
	}
	return inputs, errs
}

// parse sets the input's form and name if its value is a tagged field of that form.
// Other values return false; a field in the form struct without a form tag causes an error.
//
//	<form for={ s.Profile }><input name="age" value={ s.Profile.Age }/></form>     Text("age")
//	                                                   ^^^^^^^^^ ^^^                    ^^^^^
//	                                                   the form  the field               the field's form tag
func (in Input) parse(sc *scope.Scope, info gocode.TypeInfo, formFor string) (Input, bool, error) {
	expr := in.Expr()
	sel, err := gosrc.ParseSelector(expr)
	if err != nil || sel.Ptr || strings.Join(sel.Path, ".") != formFor {
		return Input{}, false, nil
	}
	st, ok := formStruct(formFor, sc, info)
	if !ok {
		return Input{}, false, nil
	}
	fd, tagged := st.Fields().ByName(sel.Sel)
	switch {
	case tagged && fd.IsList():
		return Input{}, false, nil // a list's boxes read the field
	case tagged:
		in.FormFor, in.Name = formFor, fd.InputName
		return in, true, nil
	case slices.ContainsFunc(st.Type().Fields(), func(g gosrc.Field) bool { return g.Name == sel.Sel }):
		return Input{}, false, fmt.Errorf("value={ %s }: %s has no form tag, so the form reads no input into it", expr, sel.Sel)
	}
	return Input{}, false, nil
}
