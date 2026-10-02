//go:build js && wasm

// Command core renders a counter through tree and wire alone.
package main

import (
	"syscall/js"

	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

func main() {
	count := 0
	view := func() *tree.Tree {
		t := tree.New([]string{`<span class="count">`, `</span>`})
		t.Set(0, tree.Text(count))
		return t
	}
	prev := view()
	js.Global().Set("coreRendered", js.FuncOf(func(js.Value, []js.Value) any {
		b, err := wire.Rendered(prev)
		if err != nil {
			return "error: " + err.Error()
		}
		return string(b)
	}))
	js.Global().Set("coreInc", js.FuncOf(func(js.Value, []js.Value) any {
		count++
		next := view()
		change, changed := tree.Compare(prev, next)
		prev = next
		if !changed {
			return "{}"
		}
		b, err := wire.Diff(change)
		if err != nil {
			return "error: " + err.Error()
		}
		return string(b)
	}))
	select {}
}
