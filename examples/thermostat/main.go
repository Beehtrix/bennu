// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
    "log"
    "net/http"

    "github.com/bilus/live-templ/live"
    "github.com/bilus/live-templ/live/backend/chanbackend"
)

func main() {
    app := live.NewApp(live.WithBackend(chanbackend.New()))
    defer app.Close()

    mux := http.NewServeMux()
    mux.Handle(app.Handler("/thermostat", thermostatPageComponent, mountThermostat))
	mux.Handle(app.Handler("/houses/{house}/thermostat", thermostatPageComponent, mountHouseThermostat))
	mux.Handle(app.Handler("/my/thermostat", thermostatPageComponent, mountUserThermostat))
	mux.Handle(app.Handler("/my/houses/{house}/thermostat", thermostatPageComponent, mountUserHouseThermostat))
    mux.Handle(app.Assets())
    mux.Handle(app.Socket())

    log.Fatal(http.ListenAndServe("127.0.0.1:4000", mux))
}
