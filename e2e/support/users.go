// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"strconv"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

// User is a row of the users page.
type User struct {
	ID     int
	Name   string
	Active bool
}

// directory stands in for a database: the source the page queries and never copies.
type directory struct {
	next  int
	users []User
}

func newDirectory(names ...string) *directory {
	d := &directory{}
	for _, name := range names {
		d.add(name)
	}
	return d
}

// add stores a new active user under the next id.
func (d *directory) add(name string) User {
	d.next++
	u := User{ID: d.next, Name: name, Active: true}
	d.users = append(d.users, u)
	return u
}

// get returns the user with the id.
func (d *directory) get(id int) (User, bool) {
	for _, u := range d.users {
		if u.ID == id {
			return u, true
		}
	}
	return User{}, false
}

// put stores a user's changes.
func (d *directory) put(u User) {
	for i := range d.users {
		if d.users[i].ID == u.ID {
			d.users[i] = u
		}
	}
}

// newUserForm is the add form, one input for the name.
type newUserForm struct {
	form.Form
	Name string `form:"name"`
}

// users is the page state of /users.
type users struct {
	dir     *directory
	Users   *stream.Stream[User]
	NewUser newUserForm
	Count   int
}

func mountUsers(live.Ctx) (*users, error) {
	return newUsers(newDirectory("ada", "grace", "linus")), nil
}

// newUsers returns the page state over a directory, with every user inserted.
func newUsers(dir *directory) *users {
	u := &users{dir: dir, Users: stream.New("users", userID)}
	for _, user := range dir.users {
		u.Users.Insert(user)
	}
	u.Count = len(dir.users)
	return u
}

// userID returns a user's DOM id.
func userID(u User) string { return "users-" + strconv.Itoa(u.ID) }

// Add stores the form's name as a user and inserts its row.
func (u *users) Add(lv live.Ctx) {
	if u.NewUser.Name == "" {
		return
	}
	u.Users.Insert(u.dir.add(u.NewUser.Name))
	u.Count = len(u.dir.users)
	u.NewUser = newUserForm{}
}

// Toggle flips a user between active and inactive and patches its row.
func (u *users) Toggle(lv live.Ctx, id int) {
	user, ok := u.dir.get(id)
	if !ok {
		return
	}
	user.Active = !user.Active
	u.dir.put(user)
	u.Users.Insert(user)
}

// status names a user's state for the row.
func status(u User) string {
	if u.Active {
		return "active"
	}
	return "inactive"
}

func usersComponent(lv live.Ctx, u *users) live.Component {
	return component.Must(component.New(
		usersPage(lv, u).Render,
		func(context.Context) (*tree.Tree, error) {
			return usersPageTree(lv, u)
		},
	))
}
