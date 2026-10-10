// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// checkboxPlaces is the state of /checkbox-places, with a lock on a box.
type checkboxPlaces struct {
	Prefs  prefs
	Locked bool
}

// prefs is a form with a note and two boxes.
type prefs struct {
	form.Form
	Note  string `form:"note"`
	Agree bool   `form:"agree"`
	News  bool   `form:"news"`
}

// Changed runs on every change event, after the decode and the rules.
func (p *prefs) Changed(lv bennu.Ctx) {}

func mountCheckboxPlaces(bennu.Ctx) (*checkboxPlaces, error) {
	return &checkboxPlaces{Prefs: form.New(prefs{Agree: true, News: true}), Locked: true}, nil
}
