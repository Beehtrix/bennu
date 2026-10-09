// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"log"
	"strings"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

type profile struct {
	form.Form
	Name     string  `form:"name" validate:"required,min=3"`
	Email    string  `form:"email" validate:"required,email"`
	Age      int     `form:"age" validate:"required,gte=18"`
	Nickname *string `form:"nickname"`
	Agree    bool    `form:"agree" validate:"required"`
}

type signup struct {
	Profile profile
	Choice  preferences
	Items   []*task
	Saved   string
	Chosen  string
}

func (p *profile) Changed(lv bennu.Ctx) {}

func (p *profile) Validate() {
	if !p.Parsed() {
		return
	}
	if p.Used("email") && p.Email == "banned@example.com" {
		p.AddError("email", "is not allowed")
	}
}

func (s *signup) Save(lv bennu.Ctx) {
	s.Profile.Name = strings.TrimSpace(s.Profile.Name)
	if err := form.Validate(&s.Profile); err != nil {
		log.Printf("validate signup: %v", err)
		s.Profile.AddError("name", "could not validate form")
		return
	}
	if s.Profile.HasErrors() {
		return
	}
	s.Saved = s.Profile.Name + " <" + s.Profile.Email + ">"
	s.Profile = profile{}
}

func (s *signup) Load(lv bennu.Ctx) {
	s.Profile = form.New(profile{
		Name: "Ada Lovelace", Email: "ada@example.com", Age: 30,
	})
}

type shade string

const (
	light shade = "light"
	dark  shade = "dark"
)

type preferences struct {
	form.Form
	Colors []string `form:"colors[]" validate:"required"`
	Gloss  bool     `form:"finish[]" value:"gloss" validate:"required"`
	Matte  bool     `form:"finish[]" value:"matte"`
	Shade  shade    `form:"shade" validate:"required,oneof=light dark"`
}

func (p *preferences) Changed(lv bennu.Ctx) {}

func (s *signup) Choose(lv bennu.Ctx) {
	if s.Choice.HasErrors() {
		return
	}
	s.Chosen = strings.Join(s.Choice.Colors, ", ") + "; " + string(s.Choice.Shade)
	if s.Choice.Gloss {
		s.Chosen += "; gloss"
	}
	if s.Choice.Matte {
		s.Chosen += "; matte"
	}
}

type taskForm struct {
	form.Form
	Title string `form:"title" validate:"required,min=3"`
}

type task struct {
	ID    string
	Title string
	Edit  taskForm
}

func newTask(id, title string) *task {
	return &task{ID: id, Title: title, Edit: form.New(taskForm{Title: title})}
}

func (f *taskForm) Changed(lv bennu.Ctx) {}

func (t *task) Save(lv bennu.Ctx) {
	if !t.Edit.HasErrors() {
		t.Title = t.Edit.Title
	}
}

func (t *task) Undo(lv bennu.Ctx) {
	t.Edit = form.New(taskForm{Title: t.Title})
}

func mountSignup(lv bennu.Ctx) (*signup, error) {
	return &signup{Items: []*task{
		newTask("1", "Read the guide"),
		newTask("2", "Try the example"),
	}}, nil
}
