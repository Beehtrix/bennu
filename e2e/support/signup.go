// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"strings"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// signup is the page state, with the signup form and the last saved email.
type signup struct {
	Profile profile
	Saved   string
	Submits int // every submit, valid or not
}

// profile is the signup form, one tagged field per input.
type profile struct {
	form.Form
	Email string `form:"email"`
	Age   int    `form:"age" validate:"required"`
	Agree bool   `form:"agree"`
}

// Validate checks each used input.
func (p *profile) Validate() {
	if p.Used("email") && !strings.Contains(p.Email, "@") {
		p.AddError("email", "must contain @")
	}
	if p.Used("age") && !p.Malformed("age") && !p.Blank("age") && p.Age < 18 {
		p.AddError("age", "must be 18 or older")
	}
	if p.Used("agree") && !p.Agree {
		p.AddError("agree", "must be accepted")
	}
}

// Changed runs on every change event, after the decode and the rules.
func (p *profile) Changed(lv bennu.Ctx) {}

// Save counts the submit, then stores a valid signup's email and resets the form.
func (s *signup) Save(lv bennu.Ctx) {
	s.Submits++
	if s.Profile.HasErrors() {
		return
	}
	s.Saved = s.Profile.Email
	s.Profile = profile{}
}

func mountSignup(bennu.Ctx) (*signup, error) { return &signup{}, nil }

// signupOnSubmit is the signup page state for a form without phx-change.
type signupOnSubmit struct {
	Profile profile
	Saved   string
	Submits int
}

// Save runs the signup page's Save on the same fields.
func (s *signupOnSubmit) Save(lv bennu.Ctx) { (*signup)(s).Save(lv) }

func mountSignupOnSubmit(bennu.Ctx) (*signupOnSubmit, error) { return &signupOnSubmit{}, nil }

// confirmation is the state of /confirmation, with the saved email.
type confirmation struct {
	Account account
	Saved   string
}

// account is a form with an email and its confirmation.
type account struct {
	form.Form
	Email   string `form:"email"`
	Confirm string `form:"confirm"`
}

// Validate checks that the confirmation matches the email.
func (a *account) Validate() {
	if a.Used("confirm") && a.Confirm != a.Email {
		a.AddError("confirm", "must match")
	}
}

// Save lowercases both emails, validates them again and stores the email.
func (c *confirmation) Save(lv bennu.Ctx) {
	c.Account.Email = strings.ToLower(c.Account.Email)
	c.Account.Confirm = strings.ToLower(c.Account.Confirm)
	if err := form.Validate(&c.Account); err != nil {
		c.Account.AddError("email", err.Error())
		return
	}
	if c.Account.HasErrors() {
		return
	}
	c.Saved = c.Account.Email
}

func mountConfirmation(bennu.Ctx) (*confirmation, error) { return &confirmation{}, nil }

// assignment is the state of /assignment, with its form.
type assignment struct {
	Person person
}

// person is a form with a name and a note.
type person struct {
	form.Form
	Name string `form:"name"`
	Note string `form:"note"`
}

// Changed runs on every change event, after the decode and the rules.
func (p *person) Changed(lv bennu.Ctx) {}

// Fill sets the name outside the form's events.
func (a *assignment) Fill(lv bennu.Ctx) { a.Person.Name = "Grace" }

func mountAssignment(bennu.Ctx) (*assignment, error) {
	return &assignment{Person: form.New(person{Name: "Ada"})}, nil
}
