package main

import (
	"context"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/bilus/live-templ/component"
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

// thirdState is a page written by hand in the shape livegen writes: a live
// template over the page's own state, called in a stream row.
type thirdState struct {
	db    map[int]User
	Users *stream.Stream[User]
}

func (t *thirdState) Toggle(lv live.Ctx, id int) {
	u, ok := t.db[id]
	if !ok {
		return
	}
	u.Active = !u.Active
	t.db[id] = u
	t.Users.Insert(u, stream.UpdateOnly())
}

func mountThird(lv live.Ctx) (*thirdState, error) {
	t := &thirdState{db: seed(), Users: stream.New("users", userKey)}
	t.Users.Reset([]User{t.db[1], t.db[2]})
	return t, nil
}

// thirdButtonsTree renders the row's buttons, a live template over the page's state.
func thirdButtonsTree(lv live.Ctx, t *thirdState, id int) (*tree.Tree, error) {
	tr := tree.New([]string{"<button class=\"toggle\" phx-click=\"", "\" phx-value-id=\"", "\">toggle</button>"})
	tr.Set(0, tree.Text(live.On(lv, t.Toggle)))
	tr.Set(1, tree.Text(live.Arg[int](id)))
	return tr, nil
}

func (t *thirdState) DispatchTable() live.DispatchTable {
	return live.DispatchTable{
		"thirdState:Toggle": func(lv live.Ctx, e live.Event) error {
			id, err := live.Param[int](e, "id")
			if err != nil {
				return err
			}
			t.Toggle(lv, id)
			return nil
		},
	}
}

// DispatchTarget returns the page's state for every row id of the stream, without a replay.
func (t *thirdState) DispatchTarget(id string) (any, bool) {
	if keys := component.RowKeys(id, "Users.Items()"); len(keys) == 1 {
		return t, true
	}
	return nil, false
}

func thirdTree(lv live.Ctx, t *thirdState) (*tree.Tree, error) {
	page := tree.New([]string{"<table><tbody id=\"users\" phx-update=\"stream\">", "</tbody></table>"})
	batch := t.Users.Consume(lv)
	rows := tree.NewList([]string{"", ""})
	rows.Stream = batch.Stream()
	for id, u := range batch.Items() {
		row := rows.Row()
		root := tree.NewRoot([]string{"<tr id=\"", "\"><td class=\"name\">", "</td><td class=\"status\">", "</td><td>", "</td></tr>"})
		root.Set(0, tree.Text(id))
		root.Set(1, tree.Text(u.Name))
		root.Set(2, tree.Text(status(u)))
		child, err := thirdButtonsTree(lv.WithID(live.RowID("Users.Items()", id)), t, u.ID)
		if err != nil {
			return nil, err
		}
		root.Set(3, child)
		row.Set(0, root)
		if err := row.Add(id); err != nil {
			return nil, err
		}
	}
	page.Set(0, rows)
	return page, nil
}

// thirdHTML writes the dead render by hand, with the same markup as the tree.
func thirdHTML(lv live.Ctx, t *thirdState) func(ctx context.Context, w io.Writer) error {
	return func(ctx context.Context, w io.Writer) error {
		var b strings.Builder
		b.WriteString(`<table><tbody id="users" phx-update="stream">`)
		for id, u := range t.Users.Items() {
			name := live.On(lv.WithID(live.RowID("Users.Items()", id)), t.Toggle)
			fmt.Fprintf(&b, `<tr id="%s"><td class="name">%s</td><td class="status">%s</td><td><button class="toggle" phx-click="%s" phx-value-id="%d">toggle</button></td></tr>`,
				html.EscapeString(id), html.EscapeString(u.Name), status(u), html.EscapeString(name), u.ID)
		}
		b.WriteString(`</tbody></table>`)
		_, err := io.WriteString(w, b.String())
		return err
	}
}

func thirdComponent(lv live.Ctx, t *thirdState) live.Component {
	return component.Must(component.New(thirdHTML(lv, t), func(context.Context) (*tree.Tree, error) { return thirdTree(lv, t) }))
}
