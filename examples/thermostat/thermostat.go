// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "github.com/bilus/live-templ/live"

type Thermostat struct {
    Temperature int
}

func mountThermostat(ctx live.Ctx) (*Thermostat, error) {
    return &Thermostat{Temperature: 70}, nil
}

func (t *Thermostat) IncTemperature() {
    t.Temperature++
}

func mountHouseThermostat(ctx live.Ctx) (*Thermostat, error) {
    house := ctx.Request.PathValue("house")
    return &Thermostat{Temperature: getHouseReading(house)}, nil
}

func mountUserThermostat(ctx live.Ctx) (*Thermostat, error) {
    userID, err := userIDFromRequest(ctx.Request)
    if err != nil {
        return nil, err
    }
    return &Thermostat{Temperature: getUserReading(userID)}, nil
}

func mountUserHouseThermostat(ctx live.Ctx) (*Thermostat, error) {
    userID, err := userIDFromRequest(ctx.Request)
    if err != nil {
        return nil, err
    }
    house := ctx.Request.PathValue("house")
    return &Thermostat{Temperature: getUserHouseReading(userID, house)}, nil
}
