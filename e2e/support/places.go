// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// radioPlaces is the state of /radio-places, with a group the page can hide.
type radioPlaces struct {
	Choice places
	Show   bool
}

// places is a form with an optional radio group in each place.
type places struct {
	form.Form
	Note  string `form:"note"`
	Shade string `form:"shade"`
	Size  string `form:"size"`
	Fit   string `form:"fit"`
}

// Changed runs on every change event, after the decode and the rules.
func (p *places) Changed(lv bennu.Ctx) {}

func mountRadioPlaces(bennu.Ctx) (*radioPlaces, error) {
	return &radioPlaces{Choice: form.New(places{Shade: "dark", Size: "l", Fit: "slim"})}, nil
}
