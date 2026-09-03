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
    mux.Handle(app.Handler("/thermostat", thermostatPageComponent, mountThermostat))
	mux.Handle(app.Handler("/houses/{house}/thermostat", thermostatPageComponent,
		mountHouseThermostat))
	mux.Handle(app.Handler("/my/thermostat", thermostatPageComponent, mountUserThermostat,
		live.WithSession(func(req *http.Request) map[string]string {
			// TODO: Fill it out to read from req.
		})))
	
    mux.Handle(app.Assets())
    mux.Handle(app.Socket())

    log.Fatal(http.ListenAndServe("127.0.0.1:4000", mux))
}
