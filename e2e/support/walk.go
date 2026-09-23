// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// hand is a nested instance's state whose component is written by hand,
// so livegen inlines nothing for it.
type hand struct {
	Count int
}

func (h *hand) Inc(lv live.Ctx) { h.Count++ }

// DispatchTable is written by hand, as livegen would write it.
func (h *hand) DispatchTable() live.DispatchTable {
	return live.DispatchTable{
		"hand:Inc": func(lv live.Ctx, _ live.Event) error {
			h.Inc(lv)
			return nil
		},
	}
}

// handPanelTree is the tree rendering function livegen would write.
func handPanelTree(lv live.Ctx, h *hand) (*tree.Tree, error) {
	t := tree.New([]string{"<span class=\"count\">", "</span> <button phx-click=\"", "\">+</button>"})
	t.Set(0, tree.Text(h.Count))
	t.Set(1, tree.Text(live.On(lv, h.Inc)))
	return t, nil
}

// handPanel renders the tree's markup.
func handPanel(lv live.Ctx, h *hand) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		t, err := handPanelTree(lv, h)
		if err != nil {
			return err
		}
		_, err = w.Write(t.MarshalHTML())
		return err
	})
}

// walk is the page state: the hand under the id Hand.
type walk struct {
	Hand hand
}

func mountWalk(live.Ctx) (*walk, error) {
	return &walk{}, nil
}

func walkComponent(lv live.Ctx, w *walk) live.Component {
	return component.Must(component.New(
		walkPage(lv, w).Render,
		func(context.Context) (*tree.Tree, error) {
			return walkPageTree(lv, w)
		},
	))
}
