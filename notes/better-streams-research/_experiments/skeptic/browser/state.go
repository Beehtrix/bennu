package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/form"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

type User struct {
	ID     int
	Name   string
	Active bool
	Tags   []string
}

func userKey(u User) any { return u.ID }

func status(u User) string {
	if u.Active {
		return "active"
	}
	return "inactive"
}

func seed() map[int]User {
	return map[int]User{1: {ID: 1, Name: "ada", Tags: []string{"a"}}, 2: {ID: 2, Name: "grace", Tags: []string{"g", "h"}}}
}

// jsState is the page with JS commands in its rows.
type jsState struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func (t *jsState) Touch(lv live.Ctx, id int) {
	u := t.db[id]
	u.Name += "!"
	t.db[id] = u
	t.Users.Insert(u, stream.UpdateOnly())
}

func toggleJS() string {
	return `[["toggle_class",{"names":["open"],"to":{"closest":"tr"}}]]`
}

func mountJS(lv live.Ctx) (*jsState, error) {
	t := &jsState{db: seed(), Users: stream.New("users", userKey)}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t, nil
}

func jsComponent(lv live.Ctx, t *jsState) live.Component {
	return component.Must(component.New(jsPage(lv, t).Render, func(context.Context) (*tree.Tree, error) { return jsPageTree(lv, t) }))
}

// nestedState is the page with a keyed loop in each stream row.
type nestedState struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func (t *nestedState) AddTag(lv live.Ctx, id int) {
	u := t.db[id]
	u.Tags = append([]string{fmt.Sprintf("n%d", len(u.Tags))}, u.Tags...)
	t.db[id] = u
	t.Users.Insert(u, stream.UpdateOnly())
}

func mountNested(lv live.Ctx) (*nestedState, error) {
	t := &nestedState{db: seed(), Users: stream.New("users", userKey)}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t, nil
}

func nestedComponent(lv live.Ctx, t *nestedState) live.Component {
	return component.Must(component.New(nestedPage(lv, t).Render, func(context.Context) (*tree.Tree, error) { return nestedPageTree(lv, t) }))
}

// renameForm is the one form struct all rows share.
type renameForm struct {
	form.Form
	ID   int    `form:"id"`
	Name string `form:"name"`
}

type formState struct {
	db     map[int]User
	Users  *stream.Stream[User]
	Rename renameForm
	Last   string
}

func (t *formState) Save(lv live.Ctx) {
	u, ok := t.db[t.Rename.ID]
	if !ok {
		return
	}
	u.Name = t.Rename.Name
	t.db[u.ID] = u
	t.Last = fmt.Sprintf("%d=%s", u.ID, u.Name)
	t.Users.Insert(u, stream.UpdateOnly())
	t.Rename = renameForm{}
}

func mountForm(lv live.Ctx) (*formState, error) {
	t := &formState{db: seed(), Users: stream.New("users", userKey)}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t, nil
}

func formComponent(lv live.Ctx, t *formState) live.Component {
	return component.Must(component.New(formPage(lv, t).Render, func(context.Context) (*tree.Tree, error) { return formPageTree(lv, t) }))
}

// panelState is a nested component holding a stream and its rows' handlers.
type panelState struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func newPanel(stream_ string, names ...string) panelState {
	p := panelState{db: map[int]User{}, Users: stream.New(stream_, userKey)}
	var all []User
	for i, n := range names {
		p.db[i+1] = User{ID: i + 1, Name: n}
		all = append(all, p.db[i+1])
	}
	p.Users.Reset(all)
	return p
}

func (p *panelState) Toggle(lv live.Ctx, id int) {
	u := p.db[id]
	u.Active = !u.Active
	p.db[id] = u
	p.Users.Insert(u, stream.UpdateOnly())
}

type panelsState struct{ Left, Right panelState }

func mountPanels(lv live.Ctx) (*panelsState, error) {
	return &panelsState{Left: newPanel("left", "ada", "grace"), Right: newPanel("right", "linus")}, nil
}

func mountPanelsDup(lv live.Ctx) (*panelsState, error) {
	return &panelsState{Left: newPanel("users", "ada", "grace"), Right: newPanel("users", "linus")}, nil
}

func panelsComponent(lv live.Ctx, t *panelsState) live.Component {
	return component.Must(component.New(panelPage(lv, t).Render, func(context.Context) (*tree.Tree, error) { return panelPageTree(lv, t) }))
}

// plainState is the page whose rows call a plain component with a handler's name.
type plainState struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func (t *plainState) Toggle(lv live.Ctx, id int) {
	u, ok := t.db[id]
	if !ok {
		return
	}
	u.Active = !u.Active
	t.db[id] = u
	t.Users.Insert(u, stream.UpdateOnly())
}

func mountPlain(lv live.Ctx) (*plainState, error) {
	t := &plainState{db: seed(), Users: stream.New("users", userKey)}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t, nil
}

func plainComponent(lv live.Ctx, t *plainState) live.Component {
	return component.Must(component.New(plainPage(lv, t).Render, func(context.Context) (*tree.Tree, error) { return plainPageTree(lv, t) }))
}

func main() {
	addr := "127.0.0.1:4477"
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/js", jsComponent, mountJS))
	mux.Handle(app.Handler("/nested", nestedComponent, mountNested))
	mux.Handle(app.Handler("/form", formComponent, mountForm))
	mux.Handle(app.Handler("/panels", panelsComponent, mountPanels))
	mux.Handle(app.Handler("/panels-dup", panelsComponent, mountPanelsDup))
	mux.Handle(app.Handler("/plain", plainComponent, mountPlain))
	mux.Handle(app.Handler("/third", thirdComponent, mountThird))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	log.Println("skeptic server on http://" + addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
