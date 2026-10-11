// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"strings"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// groups stores the page's groups form and last saved choice.
type groups struct {
	Choice choice
	Saved  string
}

// color defines the named string value of a checkbox.
type color string

const (
	red  color = "red"
	blue color = "blue"
)

// palette lists the available colors, with one checkbox per color.
var palette = []color{red, blue}

// shade defines the radio group's string value.
type shade string

const (
	light shade = "light"
	dark  shade = "dark"
)

// choice stores the groups form: checked colors, the chosen shade and the Gloss and Matte finish bools.
type choice struct {
	form.Form
	Colors []color `form:"colors[]"`
	Shade  shade   `form:"shade"`
	Gloss  bool    `form:"finish[]" value:"gloss"`
	Matte  bool    `form:"finish[]" value:"matte"`
}

// Validate requires at least one color after the user touches the group.
func (c *choice) Validate() {
	if c.Used("colors[]") && len(c.Colors) == 0 {
		c.AddError("colors[]", "pick at least one color")
	}
}

// Changed handles each change event after decoding and validation, without further action.
func (c *choice) Changed(lv bennu.Ctx) {}

// Save records the colors and shade when the form has no errors,
// appending +gloss or +matte for each selected finish.
func (g *groups) Save(lv bennu.Ctx) {
	if g.Choice.HasErrors() {
		return
	}
	names := make([]string, len(g.Choice.Colors))
	for i, c := range g.Choice.Colors {
		names[i] = string(c)
	}
	g.Saved = strings.Join(names, ",") + "/" + string(g.Choice.Shade)
	if g.Choice.Gloss {
		g.Saved += "+gloss"
	}
	if g.Choice.Matte {
		g.Saved += "+matte"
	}
}

// mountGroups initializes the page with no checked colors and the light shade selected.
func mountGroups(bennu.Ctx) (*groups, error) {
	return &groups{Choice: form.New(choice{Shade: light})}, nil
}

// mountGroupsPreset initializes the page with red checked.
func mountGroupsPreset(bennu.Ctx) (*groups, error) {
	return &groups{Choice: form.New(choice{Colors: []color{red}, Shade: light})}, nil
}

// Pick sets the list of colors to blue alone.
func (g *groups) Pick(lv bennu.Ctx) { g.Choice.Colors = []color{blue} }
