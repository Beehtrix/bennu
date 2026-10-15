// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"log"

	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/livectx"
)

// DeadRender mounts v with disconnected lv and renders HTML.
// The handlers' panic recovery guards both steps. Any failure is logged.
// Failure returns no markup and a report with phase, error text and state after Mount.
// For a panic, the report also contains stack frames.
func DeadRender(v View, lv livectx.Ctx) (string, *effect.CrashReport) {
	var state any
	var html string
	err := guard(func() error {
		var err error
		if state, err = v.Mount(lv); err != nil {
			return err
		}
		t, err := render(v, lv, state)
		if err != nil {
			return err
		}
		html = string(t.MarshalHTML())
		return nil
	})
	if err != nil {
		log.Printf("interpreter: dead render crashed: %v%s", err, effect.StackText(err))
		report := newCrashReport(PhaseDeadRender, nil, err, state)
		return "", &report
	}
	return html, nil
}
