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
		live.WithSession(func(req *http.Request) (map[string]string, error) {
			c, err := req.Cookie("user")
			if err != nil {
				return nil, nil // no cookie, no session: the mount rejects the page
			}
			return map[string]string{"user": c.Value}, nil
		})))
	mux.Handle(app.Handler("/my/houses/{house}/thermostat", thermostatPageComponent,
		mountUserHouseThermostat, live.WithSession(readSession)))
    mux.Handle(app.Assets())
    mux.Handle(app.Socket())

    log.Fatal(http.ListenAndServe("127.0.0.1:4000", mux))
}
