// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"slices"
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// todo is an item of the list page: an id and a title.
type todo struct {
	ID    int
	Title string
}

// list is the page state of /list: the items, the count of items ever added,
// the tags and the value a row sent last.
type list struct {
	Items  []*todo
	Added  int
	Tags   []string
	Tagged int
}

func newList(titles ...string) *list {
	l := &list{Tags: []string{"plain", "a/b:c%", "x y"}}
	for _, title := range titles {
		l.add(title)
	}
	return l
}

// add appends an item with the next id.
func (l *list) add(title string) *todo {
	l.Added++
	it := &todo{ID: l.Added, Title: title}
	l.Items = append(l.Items, it)
	return it
}

// next returns the letter after the last one added.
func (l *list) next() string { return string(rune('a' + l.Added)) }

func mountList(live.Ctx) (*list, error)      { return newList("a", "b", "c"), nil }
func mountEmptyList(live.Ctx) (*list, error) { return newList(), nil }

// mountDupList gives two items one id, a duplicate key.
func mountDupList(live.Ctx) (*list, error) {
	l := newList("a", "b")
	l.Items[1].ID = l.Items[0].ID
	return l, nil
}

// Add appends the next letter.
func (l *list) Add(lv live.Ctx) { l.add(l.next()) }

// AddFirst inserts the next letter at the front.
func (l *list) AddFirst(lv live.Ctx) {
	it := l.add(l.next())
	l.Items = append([]*todo{it}, l.Items[:len(l.Items)-1]...)
}

// RemoveLast drops the last item.
func (l *list) RemoveLast(lv live.Ctx) {
	if len(l.Items) > 0 {
		l.Items = l.Items[:len(l.Items)-1]
	}
}

// Clear drops every item.
func (l *list) Clear(lv live.Ctx) { l.Items = nil }

// Reverse reverses the items and the tags.
func (l *list) Reverse(lv live.Ctx) {
	slices.Reverse(l.Items)
	slices.Reverse(l.Tags)
}

// Rotate moves the first item to the end.
func (l *list) Rotate(lv live.Ctx) {
	if len(l.Items) > 1 {
		l.Items = append(l.Items[1:], l.Items[0])
	}
}

// Rename appends an exclamation mark to every title.
func (l *list) Rename(lv live.Ctx) {
	for _, it := range l.Items {
		it.Title += "!"
	}
}

// RotateRename rotates and renames at once.
func (l *list) RotateRename(lv live.Ctx) {
	l.Rotate(lv)
	l.Rename(lv)
}

// Churn reverses the items, inserts the next letter at the front and renames every item.
func (l *list) Churn(lv live.Ctx) {
	l.Reverse(lv)
	l.AddFirst(lv)
	l.Rename(lv)
}

// Shout uppercases the item's title.
func (l *list) Shout(lv live.Ctx, id int) {
	for _, it := range l.Items {
		if it.ID == id {
			it.Title = strings.ToUpper(it.Title)
		}
	}
}

// Remove drops the item.
func (l *list) Remove(lv live.Ctx, id int) {
	l.Items = slices.DeleteFunc(l.Items, func(it *todo) bool { return it.ID == id })
}

// Tag records the value a row sent.
func (l *list) Tag(lv live.Ctx, n int) { l.Tagged = n }

func listComponent(lv live.Ctx, l *list) live.Component {
	return component.Must(component.New(
		listPage(lv, l).Render,
		func(context.Context) (*tree.Tree, error) {
			return listPageTree(lv, l)
		},
	))
}
