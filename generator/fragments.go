// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	_ "embed"

	"github.com/bilus/live-templ/fragment"
)

//go:embed fragments.src
var fragmentSource string

// fragments is livegen's own fragments file.
var fragments = parseFragments()

// parseFragments reads the embedded file, and panics on a mistake in it.
func parseFragments() fragment.File {
	f, err := fragment.Parse("fragments.src", []byte(fragmentSource))
	if err != nil {
		panic(err)
	}
	return f
}
