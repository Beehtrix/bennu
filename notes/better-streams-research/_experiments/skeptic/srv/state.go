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

// Tag is an element of a keyed loop nested in a stream row.
type Tag struct {
	ID    int
	Label string
}

// Item is a row of the stream.
type Item struct {
	ID     int
	Name   string
	Active bool
	Tags   []*Tag
}

// page is the page state: a database stand-in and the stream.
type page struct {
	db    map[int]*Item
	Items *stream.Stream[*Item]
	Calls int
}

func mountPage(lv live.Ctx) (*page, error) {
	p := &page{db: map[int]*Item{}, Items: stream.New("items", func(it *Item) any { return it.ID })}
	var all []*Item
	for i, name := range []string{"ada", "grace", "linus"} {
		it := &Item{ID: i + 1, Name: name, Tags: []*Tag{{ID: 1, Label: "a"}, {ID: 2, Label: "b"}}}
		p.db[it.ID] = it
		all = append(all, it)
	}
	p.Items.Reset(all)
	return p, nil
}

// Toggle flips the item and inserts its row again.
func (p *page) Toggle(lv live.Ctx, id int) {
	it, ok := p.db[id]
	if !ok {
		return
	}
	p.Calls++
	it.Active = !it.Active
	p.Items.Insert(it, stream.UpdateOnly())
}

// Swap reverses the item's tags and inserts its row again.
func (p *page) Swap(lv live.Ctx, id int) {
	it, ok := p.db[id]
	if !ok {
		return
	}
	it.Tags[0], it.Tags[1] = it.Tags[1], it.Tags[0]
	p.Items.Insert(it, stream.UpdateOnly())
}

func status(it *Item) string {
	if it.Active {
		return "active"
	}
	return "inactive"
}

func pageComponent(lv live.Ctx, p *page) live.Component {
	return component.Must(component.New(
		rowPage(lv, p).Render,
		func(context.Context) (*tree.Tree, error) { return rowPageTree(lv, p) },
	))
}

func main() {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/p", pageComponent, mountPage))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	log.Println("skeptic fixture on http://127.0.0.1:4117")
	log.Fatal(http.ListenAndServe("127.0.0.1:4117", mux))
}
