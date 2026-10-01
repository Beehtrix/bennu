// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"fmt"
	"log"
)

// DeadRender mounts v over a disconnected lv and renders HTML.
// It guards both steps with the handlers' panic recovery and logs any failure.
// A crash returns no markup and a report with phase, error text and state after Mount.
// A panic's report also includes its stack frames.
func DeadRender(v View, lv Ctx) (string, *CrashReport) {
	var state any
	var html string
	err := guard(func() error {
		var err error
		if state, err = v.Mount(lv); err != nil {
			return err
		}
		t, err := v.Render(lv, state)
		if err != nil {
			return fmt.Errorf("render: %w", err)
		}
		html = string(t.MarshalHTML())
		return nil
	})
	if err != nil {
		log.Printf("interpreter: dead render crashed: %v%s", err, stackText(err))
		report := newCrashReport(PhaseDeadRender, nil, err, state)
		return "", &report
	}
	return html, nil
}
