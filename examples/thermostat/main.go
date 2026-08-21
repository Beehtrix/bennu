// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
    "log"
    "net/http"

    "github.com/bilus/live-templ/live"
    "github.com/bilus/live-templ/live/backend/chanbackend" // TODO: Better package name.
)

func main() {
    app := live.NewApp(live.WithBackend(chanbackend.New()))
    defer app.Close()

    mux := http.NewServeMux()
    mux.Handle("GET /thermostat", app.Handler(thermostatPageComponent, mountThermostat))
	mux.Handle("GET /houses/{house}/thermostat", app.Handler(thermostatPageComponent, mountHouseThermostat))
	mux.Handle("GET /my/thermostat", app.Handler(thermostatPageComponent, mountUserThermostat))
	mux.Handle("GET /my/houses/{house}/thermostat", app.Handler(thermostatPageComponent, mountUserHouseThermostat))
    mux.Handle("GET /assets/", http.StripPrefix("/assets/", app.Assets()))
    mux.Handle("GET /live/websocket", app.Socket())

    log.Fatal(http.ListenAndServe("127.0.0.1:4000", mux))
}
