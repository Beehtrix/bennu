// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"log"
	"net/http"

	"github.com/bilus/live-templ/live"
)

func main() {
	app := live.NewApp()
	mux := http.NewServeMux()
	mux.Handle("GET /hello", app.Handler("hello", helloComponent, mountHello))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", app.Assets()))
	mux.Handle("GET /live/websocket", app.Socket())
	log.Println("fixture server on http://127.0.0.1:4004")
	log.Fatal(http.ListenAndServe("127.0.0.1:4004", mux))
}
