// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"github.com/bilus/live-templ/effect"
	"github.com/bilus/live-templ/message"
)

// Down is the payload a monitor receives when a process it watches ends.
type Down = message.Down

// Warnings is the payload a monitor receives with a process's warnings.
type Warnings = message.Warnings

// Warning is one warning, as lv.Warn recorded it.
type Warning = effect.Warning

// CrashReport is the report of a process's crash, which a Down may carry.
type CrashReport = effect.CrashReport

// StackFrame is one frame of a crash report's stack.
type StackFrame = effect.StackFrame
