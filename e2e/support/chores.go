// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"slices"
	"strconv"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// chores is the page state: a form for a new chore, and the rows.
type chores struct {
	New   choreForm
	Items []*chore
	next  int
}

// chore is a row with its title and an edit form.
type chore struct {
	ID    string
	Title string
	Edit  choreForm
}

// choreForm is the form of a title, for a new chore and for an edit.
type choreForm struct {
	form.Form
	Title string `form:"title" validate:"required"`
}

// Changed runs on every change event, after the decode and the rules.
func (f *choreForm) Changed(lv bennu.Ctx) {}

// Add appends a valid new chore and starts a new form.
func (s *chores) Add(lv bennu.Ctx) {
	if s.New.HasErrors() {
		return
	}
	s.next++
	s.Items = append(s.Items, newChore(strconv.Itoa(s.next), s.New.Title))
	s.New = choreForm{}
}

// Delete removes the chore with the id.
func (s *chores) Delete(lv bennu.Ctx, id string) {
	s.Items = slices.DeleteFunc(s.Items, func(t *chore) bool { return t.ID == id })
}

// Reverse puts the rows in reverse order.
func (s *chores) Reverse(lv bennu.Ctx) { slices.Reverse(s.Items) }

// Save keeps a valid edit as the row's title.
func (t *chore) Save(lv bennu.Ctx) {
	if t.Edit.HasErrors() {
		return
	}
	t.Title = t.Edit.Title
}

// newChore returns a row whose edit form starts with its title.
func newChore(id, title string) *chore {
	return &chore{ID: id, Title: title, Edit: form.New(choreForm{Title: title})}
}

// mountChores starts with two chores.
func mountChores(bennu.Ctx) (*chores, error) {
	return &chores{Items: []*chore{newChore("1", "milk"), newChore("2", "eggs")}, next: 2}, nil
}
