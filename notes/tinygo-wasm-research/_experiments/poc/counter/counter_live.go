// Copied from e2e/support/counter_live.go on 2026-09-29,
// with live.On replaced by the literal event names.

package main

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/tree"
)

// livegen_counter is in counter_templ.go as livegen wrote it. A stock templ generate
// drops it, so run livegen instead.
var _ = livegen_counter

func counterPageTree(lv live.Ctx, c *counter) (*tree.Tree, error) {
	t_qd1 := tree.New([]string{"<div id=\"counter\"><span class=\"count\">", "</span> <button phx-click=\"", "\">-</button> <button phx-click=\"", "\">+</button></div>"})
	t_qd1.Set(0, tree.Text(/*line e2e/support/counter.templ:11:25*/c.Count/*line e2e/support/counter_live.go:16:115*/))
	t_qd1.Set(1, tree.Text(/*line e2e/support/counter.templ:12:23*/"counter:Dec"/*line e2e/support/counter_live.go:17:126*/))
	t_qd1.Set(2, tree.Text(/*line e2e/support/counter.templ:13:23*/"counter:Inc"/*line e2e/support/counter_live.go:18:126*/))
	return t_qd1, nil
}

// DispatchTable maps the template's event names to the functions that
// bind their values and call their methods.
func (c *counter) DispatchTable() live.DispatchTable {
	return live.DispatchTable{
		"counter:Dec": func(lv live.Ctx, _ live.Event) error {
			c.Dec(lv)
			return nil
		},
		"counter:Inc": func(lv live.Ctx, _ live.Event) error {
			c.Inc(lv)
			return nil
		},
	}
}
