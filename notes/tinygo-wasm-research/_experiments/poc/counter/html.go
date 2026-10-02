//go:build js && wasm

package main

import (
	"bytes"
	"context"
	"net/url"
	"syscall/js"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/interpreter"
)

func init() {
	js.Global().Set("liveTemplHTML", js.FuncOf(func(js.Value, []js.Value) any {
		html, err := renderHTML()
		if err != nil {
			return "error: " + err.Error()
		}
		return html
	}))
}

// renderHTML renders the mounted counter's templ markup, like the dead render.
func renderHTML() (string, error) {
	u, err := url.Parse("http://localhost/counter")
	if err != nil {
		return "", err
	}
	lv := interpreter.NewCtx(context.Background(), "/counter", u, map[string]string{}, false)
	lv = lv.WithContext(templ.InitializeContext(lv))
	c, err := mountCounter(lv)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := counterPage(lv, c).Render(lv, &b); err != nil {
		return "", err
	}
	return b.String(), nil
}
