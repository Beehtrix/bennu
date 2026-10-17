// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"strconv"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// formValue is the page state: a form whose own method takes a value, and a box of forms.
type formValue struct {
	Top stamp
	Box stampBox
}

// stampBox is a component's state with two forms.
type stampBox struct {
	Inner stamp
	Note  stamp
	Kept  string
}

// Keep copies the note's name into Kept.
func (b *stampBox) Keep(lv bennu.Ctx) { b.Kept = b.Note.Name }

// stamp is a form whose Submit takes a number from the template.
type stamp struct {
	form.Form
	Name  string `form:"name"`
	Saved string
}

// Submit keeps the name and the template's number.
func (s *stamp) Submit(lv bennu.Ctx, n int) { s.Saved = s.Name + " " + strconv.Itoa(n) }

// mountFormValue starts with an empty form.
func mountFormValue(bennu.Ctx) (*formValue, error) { return &formValue{}, nil }
