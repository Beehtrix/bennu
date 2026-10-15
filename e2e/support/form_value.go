// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"strconv"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// formValue is the page state: a form whose own method takes a value.
type formValue struct {
	Top stamp
}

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
