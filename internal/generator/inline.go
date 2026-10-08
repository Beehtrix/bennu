// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import "github.com/bilus/bennu/internal/gosrc"

// renameState replaces the name from with to in a state expression.
func renameState(expr, from, to string) (string, error) {
	if expr == "" || from == to {
		return expr, nil
	}
	return gosrc.ReplaceIdent(expr, from, to)
}
