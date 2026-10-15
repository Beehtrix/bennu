// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

import (
	"github.com/bilus/bennu/internal/effect"
	"github.com/bilus/bennu/internal/livectx"
)

// withWarnings appends the message's warnings as one Warn effect after its others.
func (s *Interpreter) withWarnings(effects []effect.Effect) []effect.Effect {
	list := livectx.ResetWarnings(s.lv)
	if len(list) == 0 {
		return effects
	}
	return append(effects, effect.NewWarn(list))
}
