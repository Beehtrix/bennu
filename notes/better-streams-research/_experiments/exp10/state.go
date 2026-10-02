package exp

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
)

type User struct {
	ID   int
	Name string
}

// T keeps the per-row state in a map of the page state, by the row's key.
type T struct {
	db      map[int]User
	Users   *stream.Stream[User]
	Editing map[int]bool
}

func newT() *T {
	t := &T{db: map[int]User{1: {1, "ada"}, 2: {2, "grace"}}, Users: stream.New("users", func(u User) any { return u.ID }), Editing: map[int]bool{}}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t
}

// EditQuiet flips the row's flag and inserts nothing.
func (t *T) EditQuiet(lv live.Ctx, id int) { t.Editing[id] = !t.Editing[id] }

// Edit flips the row's flag and inserts the row again, from the database.
func (t *T) Edit(lv live.Ctx, id int) {
	t.Editing[id] = !t.Editing[id]
	t.Users.Insert(t.db[id], stream.UpdateOnly())
}

func (t *T) mode(id int) string {
	if t.Editing[id] {
		return "editing"
	}
	return "viewing"
}
