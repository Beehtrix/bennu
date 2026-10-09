// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

type profileDraft struct {
	form.Form
	Name string `form:"name"`
}

type start struct {
	Profile profileDraft
	Saved string
}

func (s *start) Save(lv bennu.Ctx) {
	s.Saved = "Hello, " + s.Profile.Name
}

func mountStart(bennu.Ctx) (*start, error) {
	return &start{}, nil
}
