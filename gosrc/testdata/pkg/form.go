// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package pkg

import f "github.com/bilus/live-templ/form"

type Profile struct {
	f.Form
	Name, Email string
}

type Draft struct{ Form }

type Form struct{}

type ID string
