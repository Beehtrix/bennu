// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	b "github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// S is a page state with one form.
type S struct{ Profile Profile }

// Profile is a form with one tagged field.
type Profile struct {
	form.Form
	Name string `form:"name"`
}

// Inc handles a click.
func (s *S) Inc(lv b.Ctx) {}

// Save handles the form's submit.
func (s *S) Save(lv b.Ctx) {}
