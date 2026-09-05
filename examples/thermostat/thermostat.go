// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
    "errors"

    "github.com/bilus/live-templ/live"
)

type Thermostat struct {
    Temperature int
}

func mountThermostat(lv live.Ctx) (*Thermostat, error) {
    return &Thermostat{Temperature: 70}, nil
}

func (t *Thermostat) IncTemperature(lv live.Ctx) {
    t.Temperature++
}

func (t *Thermostat) SetTemperature(lv live.Ctx, degrees int) {
    t.Temperature = degrees
}

func mountHouseThermostat(lv live.Ctx) (*Thermostat, error) {
    house := lv.PathValue("house")
    return &Thermostat{Temperature: getHouseReading(house)}, nil
}

func mountUserThermostat(lv live.Ctx) (*Thermostat, error) {
    userID := lv.Session("user")
    if userID == "" {
        return nil, errors.New("not signed in")
    }
    return &Thermostat{Temperature: getUserReading(userID)}, nil
}

func mountUserHouseThermostat(lv live.Ctx) (*Thermostat, error) {
    userID := lv.Session("user")
    if userID == "" {
        return nil, errors.New("not signed in")
    }
    house := lv.PathValue("house")
    return &Thermostat{Temperature: getUserHouseReading(userID, house)}, nil
}
