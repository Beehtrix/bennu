// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fixture

import (
	"fixture/model"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// S is a page state with forms and a field that is not one.
type S struct {
	MyForm    Profile
	Other     Profile
	Notes     Notes
	Draft     Draft
	Optional  Optional
	Groups    Groups
	Labels    Labels
	Single    Single
	Flags     Flags
	Refs      Refs
	Hidden    Hidden
	Swatch    Swatch
	Imported  Imported
	Foreign   Foreign
	Toggles   Toggles
	Grid      Grid
	Finish    Finish
	Mixed     Mixed
	Misvalued Misvalued
	Query     Query
	Items     []*Row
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
	Tags map[string]string `form:"tags"`
}

func (d *Draft) Validate(lv bennu.Ctx) {}

// Groups provides a checkbox group and a shade radio group for generation tests.
type Groups struct {
	form.Form
	Colors []string `form:"colors[]"`
	Shade  shade    `form:"shade"`
}

func (g *Groups) Validate(lv bennu.Ctx) {}

// shade defines the named string type for the radio group's value.
type shade string

// Labels tests rejection of a form slice whose input name lacks [].
type Labels struct {
	form.Form
	Tags []string `form:"tags"`
}

func (l *Labels) Validate(lv bennu.Ctx) {}

// Single tests rejection of a [] input name on a string form field.
type Single struct {
	form.Form
	Tag string `form:"tag[]"`
}

func (s *Single) Validate(lv bennu.Ctx) {}

// Flags tests rejection of a form list containing bools.
type Flags struct {
	form.Form
	On []bool `form:"on[]"`
}

func (f *Flags) Validate(lv bennu.Ctx) {}

// Refs tests rejection of a form list containing pointers.
type Refs struct {
	form.Form
	Names []*string `form:"names[]"`
}

func (r *Refs) Validate(lv bennu.Ctx) {}

// Hidden tests rejection of an unexported tagged form field.
type Hidden struct {
	form.Form
	name string `form:"name"`
}

func (h *Hidden) Validate(lv bennu.Ctx) {}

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

// Foreign supplies a form field with a struct type from another package.
type Foreign struct {
	form.Form
	Item model.Item `form:"item"`
}

func (f *Foreign) Validate(lv bennu.Ctx) {}

// Toggles supplies a form list of bools named in another package.
type Toggles struct {
	form.Form
	Flags []model.Flag `form:"flags[]"`
}

func (t *Toggles) Validate(lv bennu.Ctx) {}

// Grid supplies a form field containing a slice of slices.
type Grid struct {
	form.Form
	Rows [][]string `form:"rows[]"`
}

func (g *Grid) Validate(lv bennu.Ctx) {}

// Finish reads a form group into one bool per value.
type Finish struct {
	form.Form
	Gloss bool `form:"finish[]" value:"gloss"`
	Matte bool `form:"finish[]" value:"matte"`
}

func (f *Finish) Validate(lv bennu.Ctx) {}

// Mixed assigns one form input name to both a slice and a bool.
type Mixed struct {
	form.Form
	Colors []string `form:"colors[]"`
	Red    bool     `form:"colors[]" value:"red"`
}

func (m *Mixed) Validate(lv bennu.Ctx) {}

// Misvalued assigns a value: tag to a string form field.
type Misvalued struct {
	form.Form
	Tint string `form:"tint[]" value:"dark"`
}

func (m *Misvalued) Validate(lv bennu.Ctx) {}

// Query holds a form one field down.
type Query struct{ Editor Profile }

// Row is a loop's element with a form of its own.
type Row struct {
	ID   string
	Edit Profile
}

func (r *Row) Save(lv bennu.Ctx) {}
