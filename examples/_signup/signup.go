// Sketch of the target syntax. The bennu CLI does not support it yet.

package main

import (
	"strings"

	"github.com/bilus/bennu"
	"github.com/bilus/bennu/form"
)

// signup is the page state: the signup form and the last saved email.
type signup struct {
	Profile profile
	Saved   string
}

// profile is the signup form, one tagged field per input.
type profile struct {
	form.Form

	Name     string  `form:"name" validate:"required,min=2"`
	Email    string  `form:"email" validate:"required,email"`
	Age      int     `form:"age" validate:"required,gte=18"`
	Children int     `form:"children" validate:"required,gte=0,lte=20"`
	Nickname *string `form:"nickname"`
	Agree    bool    `form:"agree"`
}

// user is a stored profile, as the application's store returns it.
type user struct {
	Name     string
	Email    string
	Age      int
	Children int
	Nickname *string
}

// newProfile is a stored user as the form's value.
func newProfile(u user) profile {
	return form.New(profile{
		Name:     u.Name,
		Email:    u.Email,
		Age:      u.Age,
		Children: u.Children,
		Nickname: u.Nickname,
		Agree:    true,
	})
}

// Validate checks the rules the tags cannot express.
func (p *profile) Validate() {
	if p.Email == "banned@example.com" {
		p.AddError("email", "is not allowed")
	}
	// A checkbox always arrives, so acceptance is a rule, not required.
	if !p.Agree {
		p.AddError("agree", "must be accepted")
	}
}

// Changed runs on every change event, after the decode and the rules.
func (p *profile) Changed(lv bennu.Ctx) {}

// Save trims the name, then stores a valid signup.
func (s *signup) Save(lv bennu.Ctx) {
	s.Profile.Name = strings.TrimSpace(s.Profile.Name)
	form.Validate(&s.Profile)
	if s.Profile.HasErrors() {
		return
	}
	s.Saved = s.Profile.Email
	s.Profile = profile{}
}

// mountSignup starts with an empty form.
func mountSignup(lv bennu.Ctx) (*signup, error) { return &signup{}, nil }

// mountEdit starts with a stored profile in the form.
func mountEdit(lv bennu.Ctx) (*signup, error) {
	u, err := findUser(lv, lv.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return &signup{Profile: newProfile(u)}, nil
}

// findUser stands for the application's store.
func findUser(lv bennu.Ctx, id string) (user, error) { return user{}, nil }
