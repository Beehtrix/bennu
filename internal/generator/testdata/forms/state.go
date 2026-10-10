// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"fixture/model"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// S is a page state with forms and a field that is not one.
type S struct {
	MyForm   Profile
	Other    Profile
	Notes    Notes
	Optional Optional
	Groups   Groups
	Swatch   Swatch
	Imported Imported
	Finish   Finish
	Query    Query
	Items    []*Row
}

func (s *S) Save(lv bennu.Ctx) {}

// Profile is a form with two tagged fields.
type Profile struct {
	form.Form
	Name string `form:"name"`
	Age  int    `form:"age"`
}

func (p *Profile) Validate(lv bennu.Ctx) {}

// Notes is a field of the state that is not a form.
type Notes struct{}

func (n *Notes) Add(lv bennu.Ctx) {}

// Groups provides a checkbox group and a shade radio group for generation tests.
type Groups struct {
	form.Form
	Colors []string `form:"colors[]"`
	Shade  shade    `form:"shade"`
}

func (g *Groups) Validate(lv bennu.Ctx) {}

// shade defines the named string type for the radio group's value.
type shade string

// Optional is a form with a field behind a pointer.
type Optional struct {
	form.Form
	Nick *string `form:"nick"`
}

func (o *Optional) Validate(lv bennu.Ctx) {}

// Swatch supplies form fields with named types from the fixture package.
type Swatch struct {
	form.Form
	Colors []color `form:"colors[]"`
	Picks  palette `form:"picks[]"`
	Tone   tone    `form:"tone"`
}

func (s *Swatch) Validate(lv bennu.Ctx) {}

// color defines the named string value of a checkbox.
type color string

// palette groups colors in a named slice type.
type palette []color

// tone defines a named type over shade.
type tone shade

// Imported supplies form fields with named types from another package.
type Imported struct {
	form.Form
	Colors []model.Color `form:"colors[]"`
	Picks  model.Colors  `form:"picks[]"`
	Tone   model.Tone    `form:"tone"`
}

func (i *Imported) Validate(lv bennu.Ctx) {}

// Finish reads a form group into one bool per value.
type Finish struct {
	form.Form
	Gloss bool `form:"finish[]" value:"gloss"`
	Matte bool `form:"finish[]" value:"matte"`
}

func (f *Finish) Validate(lv bennu.Ctx) {}

// Query holds a form one field down.
type Query struct{ Editor Profile }

// Row is a loop's element with a form of its own.
type Row struct {
	ID   string
	Edit Profile
}

func (r *Row) Save(lv bennu.Ctx) {}
