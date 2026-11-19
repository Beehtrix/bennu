package emit

import (
	"fmt"
	"strings"
)

// treeBuilder collects one tree function: the static parts of its markup,
// and the statements that fill the slots between the parts.
//
//	<p id="count">{ c.Count }</p>
//
//	parts    "<p id=\"count\">", "</p>"
//	body     t.Set(0, livegen.Text(c.Count))
type treeBuilder struct {
	parts []string        // the closed static parts
	text  strings.Builder // the static part being written
	body  strings.Builder // the statements of the slots
}

// static adds text to the static part being written. Its signature is the
// one of qudy's emit function, so markup lines can write through it.
func (b *treeBuilder) static(format string, args ...any) {
	fmt.Fprintf(&b.text, format, args...)
}

// closePart ends the static part being written. A slot follows it, and
// the next static text starts a new part.
func (b *treeBuilder) closePart() {
	b.parts = append(b.parts, b.text.String())
	b.text.Reset()
}

// lastSlot returns the index of the slot after the last closed part.
func (b *treeBuilder) lastSlot() int {
	return len(b.parts) - 1
}

// statement adds Go code to the tree function's body.
func (b *treeBuilder) statement(code string) {
	b.body.WriteString(code)
}

// statics returns every static part, the one being written included.
func (b *treeBuilder) statics() []string {
	return append(append([]string{}, b.parts...), b.text.String())
}

// statements returns the Go code of the slots, in the order of the slots.
func (b *treeBuilder) statements() string {
	return b.body.String()
}
