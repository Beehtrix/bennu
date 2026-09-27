// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package pkg

import f "github.com/bilus/live-templ/form"

type Profile struct {
	f.Form
	Name  string `form:"name"`
	Email string `form:"email"`
}

type Draft struct{ Form }

type Form struct{}

type Account struct{ Owner Profile }

type ID string
