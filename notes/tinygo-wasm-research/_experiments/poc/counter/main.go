//go:build js && wasm

package main

import "syscall/js"

func main() {
	p := newProcess(newPage(counterComponent, mountCounter))
	js.Global().Set("liveTemplHandle", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return "error: liveTemplHandle takes one frame"
		}
		out, err := p.handle(args[0].String())
		if err != nil {
			return "error: " + err.Error()
		}
		return out
	}))
	select {}
}
