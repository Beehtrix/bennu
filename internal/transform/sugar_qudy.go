// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build qudy || generate

package transform

//go:generate qudy -runtime -o sugar_qudy_gen.go sugar_qudy.go

import (
	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/bennu/internal/gosrc"
	"github.com/bilus/bennu/internal/templsrc"
)

// desugarOnCall returns the bennu.On call for a method value, under the file's name for bennu.
func desugarOnCall(bennu, lv, method string) string {
	return qudyCapture(func() {
		//`~{bennu}.On(~lv, ~method)\
	})
}

// desugarWithID gives a live call its derived id, or marks the written one.
func desugarWithID(expr string, t liveTemplate) string {
	return gosrc.EditCallArg(expr, 0, func(call gosrc.Call, first string) string {
		if first != t.lv {
			return desugarExplicitID(first, t.lv)
		}
		if len(call.Args) < 2 {
			return first
		}
		id := t.generateUniqueID(call.Fun, call.Args[1])
		return qudyCapture(func() {
			//`~{t.lv}.WithID(~"id)\
		})
	})
}

// desugarRowID rewrites a row call's context with its row id and any element field path.
func desugarRowID(expr string, t liveTemplate, loops []*parser.ForExpression) string {
	return gosrc.EditCallArg(expr, 0, func(call gosrc.Call, first string) string {
		if first != t.lv {
			return desugarExplicitID(first, t.lv)
		}
		row, path := loops[len(loops)-1], ""
		if len(call.Args) > 1 {
			if k, fields, ok := t.elementPath(call.Args[1], loops); ok {
				row, path = loops[k], fields
			}
		}
		rowID := t.rowIDCall(row, loops)
		return qudyCapture(func() {
			//`~{t.lv}.WithID(~rowID)\
			if path != "" {
				//`.WithID(~"path)\
			}
		})
	})
}

// desugarExplicitID puts # in front of an lv.WithID call's id, literal or not.
func desugarExplicitID(expr, lv string) string {
	return gosrc.EditCallArg(expr, 0, func(call gosrc.Call, arg string) string {
		if call.Fun != lv+".WithID" || len(call.Args) != 1 {
			return arg
		}
		id, err := gosrc.ParseStringLiteral(arg)
		isStringLiteral := err == nil
		if isStringLiteral && id == "" {
			return arg
		}
		return qudyCapture(func() {
			if isStringLiteral {
				hashed := "#" + id
				//`~"hashed\
			} else {
				//`"##" + ~arg\
			}
		})
	})
}

// desugarForCall returns the livegen.For call of a form's field, with the form's sync.
func desugarForCall(lv, field string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.For(~lv, &~field, ~{formPkgName}.Sync)\
	})
}

// formWithID returns lv with the id of a form's field.
func formWithID(lv, id string) string {
	return qudyCapture(func() {
		//`~{lv}.WithID(~"id)\
	})
}

// desugarTextCall returns the form's Text call for an input name.
func desugarTextCall(field, name string) string {
	return qudyCapture(func() {
		//`~{field}.Text(~"name)\
	})
}
