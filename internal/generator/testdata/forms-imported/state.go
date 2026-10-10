// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"fixture/model"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// S is a page state with a form of another package's types.
type S struct{ Imported Imported }

// Imported supplies form fields with named types from another package.
type Imported struct {
	form.Form
	Colors []model.Color `form:"colors[]"`
	Picks  model.Colors  `form:"picks[]"`
	Tone   model.Tone    `form:"tone"`
}

func (i *Imported) Validate(lv bennu.Ctx) {}
