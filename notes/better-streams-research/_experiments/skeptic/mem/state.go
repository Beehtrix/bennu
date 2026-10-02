package fixture

import (
	"fmt"

	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
)

// N is the number of rows the mount inserts.
var N = 100000

type Item struct {
	ID     int
	Name   string
	Active bool
}

// db stands in for a database outside the page's process.
var db []Item

func load() []Item {
	if len(db) != N {
		db = make([]Item, N)
		for i := range db {
			db[i] = Item{ID: i + 1, Name: fmt.Sprintf("user number %d with a name of some length", i+1)}
		}
	}
	return db
}

type T struct {
	Items *stream.Stream[Item]
	Count int
}

func mountT(lv live.Ctx) (*T, error) {
	t := &T{Items: stream.New("items", func(it Item) any { return it.ID })}
	rows := load()
	t.Items.Reset(rows)
	t.Count = len(rows)
	return t, nil
}

// Toggle inserts one row again.
func (t *T) Toggle(lv live.Ctx, id int) {
	it := db[id-1]
	it.Active = !it.Active
	db[id-1] = it
	t.Items.Insert(it, stream.UpdateOnly())
}

// Noop changes nothing.
func (t *T) Noop(lv live.Ctx) {}

func status(it Item) string {
	if it.Active {
		return "active"
	}
	return "inactive"
}
