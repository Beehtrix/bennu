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

// Save stores a valid signup's email and starts a new form.
func (s *signup) Save(lv bennu.Ctx) {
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
}

// Save runs the signup page's Save on the same fields.
func (s *signupOnSubmit) Save(lv bennu.Ctx) { (*signup)(s).Save(lv) }

func mountSignupOnSubmit(bennu.Ctx) (*signupOnSubmit, error) { return &signupOnSubmit{}, nil }
