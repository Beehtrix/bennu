// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
    "errors"

    "github.com/bilus/bennu"
)

type Thermostat struct {
    Temperature int
}

func mountThermostat(lv bennu.Ctx) (*Thermostat, error) {
    return &Thermostat{Temperature: 70}, nil
}

func (t *Thermostat) IncTemperature(lv bennu.Ctx) {
    t.Temperature++
}

func (t *Thermostat) SetTemperature(lv bennu.Ctx, degrees int) {
    t.Temperature = degrees
}

func mountHouseThermostat(lv bennu.Ctx) (*Thermostat, error) {
    house := lv.PathValue("house")
    return &Thermostat{Temperature: getHouseReading(house)}, nil
}

func mountUserThermostat(lv bennu.Ctx) (*Thermostat, error) {
    userID := lv.Session("user")
    if userID == "" {
        return nil, errors.New("not signed in")
    }
    return &Thermostat{Temperature: getUserReading(userID)}, nil
}

func mountUserHouseThermostat(lv bennu.Ctx) (*Thermostat, error) {
    userID := lv.Session("user")
    if userID == "" {
        return nil, errors.New("not signed in")
    }
    house := lv.PathValue("house")
    return &Thermostat{Temperature: getUserHouseReading(userID, house)}, nil
}
