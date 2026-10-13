// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import "github.com/bilus/bennu/form"

// S is a page state with one form.
type S struct{ Profile Profile }

// Profile is a form with one tagged field.
type Profile struct {
	form.Form
	Name string `form:"name"`
}
