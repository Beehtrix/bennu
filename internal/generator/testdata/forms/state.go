// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// S is a page state with forms and a field that is not one.
type S struct {
	MyForm   Profile
	Other    Profile
	Notes    Notes
	Draft    Draft
	Optional Optional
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

// Draft is a form with a field the bennu CLI cannot fill.
type Draft struct {
	form.Form
	Tags []string `form:"tags"`
}

func (d *Draft) Validate(lv bennu.Ctx) {}

// Optional is a form with a field behind a pointer.
type Optional struct {
	form.Form
	Nick *string `form:"nick"`
}

func (o *Optional) Validate(lv bennu.Ctx) {}
