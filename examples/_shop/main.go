// Command shop serves a walkthrough of nested conditionals and loops.
package main

import (
	"log"
	"net/http"

	"github.com/bilus/live-templ/devtool"
	"github.com/bilus/live-templ/live"
)

func main() {
	app := live.NewApp(devtool.Enable())
	mux := http.NewServeMux()
	mux.Handle(app.Handler("/shop", shopComponent, mountShop))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	log.Println("serving http://127.0.0.1:4002/shop")
	log.Fatal(http.ListenAndServe("127.0.0.1:4002", mux))
}
