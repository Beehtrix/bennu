// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"slices"
	"strconv"
	"sync"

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

// remove drops the user with the id.
func (d *directory) remove(id int) {
	d.users = slices.DeleteFunc(d.users, func(u User) bool { return u.ID == id })
}

// directories holds a directory per name of the page's path.
type directories struct {
	mu   sync.Mutex
	byID map[string]*directory
}

func newDirectories() *directories { return &directories{byID: map[string]*directory{}} }

// get returns the directory under the name, with the three users on first use.
func (d *directories) get(name string) *directory {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.byID[name] == nil {
		d.byID[name] = newDirectory("ada", "grace", "linus")
	}
	return d.byID[name]
}

// dirs is the users pages' directories.
var dirs = newDirectories()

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

func mountUsers(lv live.Ctx) (*users, error) {
	return newUsers(dirs.get(lv.PathValue("dir"))), nil
}

// newUsers returns the page state over a directory, with its users as the rows.
func newUsers(dir *directory) *users {
	u := &users{dir: dir, Users: stream.New("users", userID)}
	u.Users.Reset(dir.users...)
	u.Count = len(dir.users)
	return u
}

// userID returns a user's DOM id.
func userID(u User) string { return "users-" + strconv.Itoa(u.ID) }

// Add stores the form's name as a user, keeping the last five rows.
func (u *users) Add(lv live.Ctx) {
	if u.NewUser.Name == "" {
		return
	}
	u.Users.Insert(u.dir.add(u.NewUser.Name), stream.Limit(-5))
	u.Count = len(u.dir.users)
	u.NewUser = newUserForm{}
}

// AddAt stores a user under the name and inserts its row at the position.
func (u *users) AddAt(lv live.Ctx, name string, at int) {
	u.Users.Insert(u.dir.add(name), stream.At(at))
	u.Count = len(u.dir.users)
}

// Toggle flips a user between active and inactive and patches its row.
func (u *users) Toggle(lv live.Ctx, id int) {
	user, ok := u.dir.get(id)
	if !ok {
		return
	}
	user.Active = !user.Active
	u.dir.put(user)
	u.Users.Insert(user, stream.UpdateOnly())
}

// Remove drops a user and its row.
func (u *users) Remove(lv live.Ctx, id int) {
	u.dir.remove(id)
	u.Users.DeleteID("users-" + strconv.Itoa(id))
	u.Count = len(u.dir.users)
}

// Reload replaces every row from the directory.
func (u *users) Reload(lv live.Ctx) {
	u.Users.Reset(u.dir.users...)
	u.Count = len(u.dir.users)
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
