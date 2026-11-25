// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import (
	"github.com/bilus/bennu"
)

// devProbe provides warning and panic handlers for the test page.
type devProbe struct{ Left int }

// Warn records a low-stock warning with the remaining item count.
func (p *devProbe) Warn(lv bennu.Ctx) { lv.Warn("low stock", "left", p.Left) }

// Take removes one item.
func (p *devProbe) Take(lv bennu.Ctx) { p.Left-- }

// Boom panics with the test value "boom".
func (p *devProbe) Boom(lv bennu.Ctx) { panic("boom") }


// mountDevProbe records a mount warning and creates a probe with two items.
func mountDevProbe(lv bennu.Ctx) (*devProbe, error) {
	lv.Warn("mounted")
	return &devProbe{Left: 2}, nil
}

// mountDevCrash crashes the page's dead render with a "mount boom" panic.
func mountDevCrash(lv bennu.Ctx) (*devProbe, error) { panic("mount boom") }

// mountDevJoinCrash panics with "connected mount boom" once connected, so
// only the page's join crashes.
func mountDevJoinCrash(lv bennu.Ctx) (*devProbe, error) {
	if lv.Connected() {
		panic("connected mount boom")
	}
	return &devProbe{Left: 2}, nil
}
