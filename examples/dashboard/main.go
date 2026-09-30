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
	mux.Handle(app.Handler("/dashboard", dashboardComponent, mountDashboard))
	mux.Handle(app.Assets())
	mux.Handle(app.Socket())

	log.Println("serving http://127.0.0.1:4001/dashboard")
	log.Fatal(http.ListenAndServe("127.0.0.1:4001", mux))
}
