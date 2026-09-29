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
	mux.Handle(app.Handler("/hello", helloComponent, mountHello))
	mux.Handle(app.Handler("/counter", counterComponent, mountCounter))
	mux.Handle(app.Handler("/board", boardComponent, mountBoard))
	mux.Handle(app.Handler("/walk", walkComponent, mountWalk))
	mux.Handle(app.Handler("/bar", barComponent, mountBar))
	mux.Handle(app.Handler("/raw", rawComponent, mountRaw))
	mux.Handle(app.Handler("/list", listComponent, mountList))
	mux.Handle(app.Handler("/list-empty", listComponent, mountEmptyList))
	mux.Handle(app.Handler("/list-dup", listComponent, mountDupList))
	mux.Handle(app.Handler("/rows", rowsComponent, mountRows))
	mux.Handle(app.Handler("/grid", gridComponent, mountGrid))
	mux.Handle(app.Handler("/users/{dir}", usersComponent, mountUsers))
	mux.Handle(app.Handler("/twins/{name}", twinsComponent, mountTwins))
	mux.Handle(app.Handler("/greet", greetComponent, mountGreeter))
	mux.Handle(app.Handler("/signup", signupComponent, mountSignup))
	mux.Handle(app.Handler("/signup-on-submit", signupOnSubmitComponent, mountSignupOnSubmit))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())
	log.Println("fixture server on http://127.0.0.1:4004")
	log.Fatal(http.ListenAndServe("127.0.0.1:4004", mux))
}
