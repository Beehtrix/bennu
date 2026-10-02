package main

import (
	"context"
	"log"
	"net/http"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

type User struct {
	ID     int
	Name   string
	Active bool
}

// Panel is a nested component that holds a stream and the handlers of its rows.
type Panel struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func newPanel(stream_ string, names ...string) Panel {
	p := Panel{db: map[int]User{}, Users: stream.New(stream_, func(u User) any { return u.ID })}
	var all []User
	for i, n := range names {
		p.db[i+1] = User{ID: i + 1, Name: n}
		all = append(all, p.db[i+1])
	}
	p.Users.Reset(all)
	return p
}

func (p *Panel) Toggle(lv live.Ctx, id int) {
	u, ok := p.db[id]
	if !ok {
		return
	}
	u.Active = !u.Active
	p.db[id] = u
	p.Users.Insert(u, stream.UpdateOnly())
}

// Remove drops the user's row.
func (p *Panel) Remove(lv live.Ctx, id int) {
	delete(p.db, id)
	p.Users.DeleteKey(id)
}

func status(u User) string {
	if u.Active {
		return "active"
	}
	return "inactive"
}

// T holds two panels. Same gives both streams one name.
type T struct {
	Left  Panel
	Right Panel
}

func mountSame(lv live.Ctx) (*T, error) {
	return &T{Left: newPanel("users", "ada", "grace"), Right: newPanel("users", "linus")}, nil
}

func mountDistinct(lv live.Ctx) (*T, error) {
	return &T{Left: newPanel("left", "ada", "grace"), Right: newPanel("right", "linus")}, nil
}

func pageComponent(lv live.Ctx, t *T) live.Component {
	return component.Must(component.New(
		page(lv, t).Render,
		func(context.Context) (*tree.Tree, error) { return pageTree(lv, t) },
	))
}

func main() {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/same", pageComponent, mountSame))
	mux.Handle(app.Handler("/distinct", pageComponent, mountDistinct))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	log.Println("skeptic fixture 2 on http://127.0.0.1:4118")
	log.Fatal(http.ListenAndServe("127.0.0.1:4118", mux))
}
