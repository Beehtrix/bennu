// Command on prints the function name and the event name of a method value.
package main

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"runtime"

	"github.com/bilus/live-templ/interpreter"
	"github.com/bilus/live-templ/live"
)

// clicker is a state with a handler.
type clicker struct{ clicks int }

// Click counts a click.
func (c *clicker) Click(live.Ctx) { c.clicks++ }

func main() {
	handler := (&clicker{}).Click
	fmt.Printf("runtime.FuncForPC name: %q\n", runtime.FuncForPC(reflect.ValueOf(handler).Pointer()).Name())
	u, err := url.Parse("http://localhost/on")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	lv := interpreter.NewCtx(context.Background(), "/on", u, map[string]string{}, false)
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()
	fmt.Println("live.On returned", live.On(lv, handler))
}
