// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package fixture holds a form struct with a field of every readable field type.
package fixture

import (
	"github.com/bilus/bennu/form"
	"github.com/bilus/bennu/internal/formstruct/internal/fixture/model"
)

// Every is a form struct with a field of every readable field type.
type Every struct {
	form.Form
	Name   string        `form:"name" validate:"required"`
	Age    int           `form:"age"`
	Big    int64         `form:"big"`
	Score  float64       `form:"score"`
	Agree  bool          `form:"agree"`
	Nick   *string       `form:"nick"`
	Rank   *int          `form:"rank"`
	Opt    *bool         `form:"opt"`
	Tags   []string      `form:"tags[]"`
	Sizes  []int         `form:"sizes[]"`
	Shade  shade         `form:"shade"`
	Tone   tone          `form:"tone"`
	Colors []color       `form:"colors[]"`
	Picks  palette       `form:"picks[]"`
	Hue    model.Tone    `form:"hue"`
	Swatch model.Colors  `form:"swatch[]"`
	Pens   []model.Color `form:"pens[]"`
	Gloss  bool          `form:"finish[]" value:"gloss"`
	Matte  bool          `form:"finish[]" value:"matte"`
	Note   string
	Extra  map[string]int
}

// Plain is a struct without an embedded form.Form.
type Plain struct{ Name string }

// shade is a named string.
type shade string

// tone is a named shade.
type tone shade

// color is a named string.
type color string

// palette is a named slice of color.
type palette []color
