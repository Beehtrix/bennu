// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// inputEvents is the state of /input-events, with counts of its events.
type inputEvents struct {
	Note    textForm
	Title   textForm
	Blurs   int
	Changes int
}

// textForm is a form with one text input.
type textForm struct {
	form.Form
	Body string `form:"body"`
}

// Touched counts the blurs of the note's input.
func (s *inputEvents) Touched(lv bennu.Ctx) { s.Blurs++ }

// Changed counts the title form's change events.
func (s *inputEvents) Changed(lv bennu.Ctx) { s.Changes++ }

func mountInputEvents(bennu.Ctx) (*inputEvents, error) { return &inputEvents{}, nil }
