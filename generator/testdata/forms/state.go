// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/live"
)

// S is a page state with forms and a field that is not one.
type S struct {
	MyForm   Profile
	Other    Profile
	Notes    Notes
	Draft    Draft
	Optional Optional
}

func (s *S) Save(lv live.Ctx) {}

// Profile is a form with two tagged fields.
type Profile struct {
	form.Form
	Name string `form:"name"`
	Age  int    `form:"age"`
}

func (p *Profile) Validate(lv live.Ctx) {}

// Notes is a field of the state that is not a form.
type Notes struct{}

func (n *Notes) Add(lv live.Ctx) {}

// Draft is a form with a field livegen cannot fill.
type Draft struct {
	form.Form
	Tags []string `form:"tags"`
}

func (d *Draft) Validate(lv live.Ctx) {}

// Optional is a form with a field behind a pointer.
type Optional struct {
	form.Form
	Nick *string `form:"nick"`
}

func (o *Optional) Validate(lv live.Ctx) {}
