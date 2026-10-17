// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build qudy || generate

package transform

//go:generate qudy -runtime -o sugar_qudy_gen.go sugar_qudy.go

import "github.com/bilus/bennu/internal/templsrc"

// desugarOnCall returns the livegen.On call for a method value, with its key.
func desugarOnCall(lv, key, method string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.On(~lv, ~"key, ~method)\
	})
}

// desugarForCall returns the livegen.For call of a form's field, with the form's sync.
func desugarForCall(lv, field string) string {
	return qudyCapture(func() {
		//`~{templsrc.LivegenPkgName}.For(~lv, &~field, ~{formPkgName}.Sync)\
	})
}


// desugarTextCall returns the form's Text call for an input name.
func desugarTextCall(field, name string) string {
	return qudyCapture(func() {
		//`~{field}.Text(~"name)\
	})
}
