// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

// CrashReport describes a page process's crash for devtools.
type CrashReport struct {
	Phase   string // join, client event or server event
	Event   string
	Values  map[string]string
	Message string
	Frames  []StackFrame
	State   string // the state printed with %+v, cut at 8 KB
}

// StackFrame is a call of a crash report's stack.
type StackFrame struct {
	Function string
	File     string
	Line     int
	Library  bool // a frame outside the main module
}
