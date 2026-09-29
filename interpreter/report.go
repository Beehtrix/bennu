// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package interpreter

// CrashReport describes a page process's crash for the overlay.
type CrashReport struct {
	Phase   string            `json:"phase"` // join or event
	Event   string            `json:"event"`
	Values  map[string]string `json:"values"`
	Message string            `json:"message"`
	Frames  []StackFrame      `json:"frames"`
	State   string            `json:"state"` // the state printed with %+v, cut at 8 KB
}

// StackFrame is a call of a crash report's stack.
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Library  bool   `json:"library"` // a frame outside the main module
}
