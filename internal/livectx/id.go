// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ID is a component id, its text kept in the render's builder.
type ID struct {
	text string           // the path, such as Box.Inner
	buf  *strings.Builder // the render's builder, or nil
	end  int              // where text may end in buf
}

// PageID returns the page's own id, the empty id the component path starts at.
func PageID() ID { return ID{} }

// ParseID returns the id with the text, or an error for a colon.
func ParseID(text string) (ID, error) {
	if strings.Contains(text, ":") {
		return ID{}, fmt.Errorf("an id cannot contain a colon: %q", text)
	}
	return ID{text: text}, nil
}

// CheckPart rejects a part of an event name that is empty or holds a slash or a colon.
func CheckPart(what, part string) error {
	if part == "" {
		return fmt.Errorf("%s cannot be empty", what)
	}
	if strings.ContainsAny(part, "/:") {
		return fmt.Errorf("%s cannot contain a slash or a colon: %q", what, part)
	}
	return nil
}

// stepChars holds the characters escaped in a step or a written id.
const stepChars = "%/:?&=.[]()#"

// writeEscaped writes s with %XX escapes, and "" as %.
func writeEscaped(b *strings.Builder, s, chars string) {
	if s == "" {
		b.WriteByte('%')
		return
	}
	const hex = "0123456789ABCDEF"
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if escapes(r, size, i, chars) {
			b.WriteByte('%')
			b.WriteByte(hex[s[i]>>4])
			b.WriteByte(hex[s[i]&15])
		} else {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
}

// escapes reports whether the rune at byte offset i takes an escape.
func escapes(r rune, size, i int, chars string) bool {
	invalid := r == utf8.RuneError && size == 1
	control := r < 0x20 || r == 0x7f
	return invalid || control || strings.ContainsRune(chars, r) || i == 0 && r == '['
}

// writeKey writes the key's escaped text, an int's digits without fmt.
func writeKey(b *strings.Builder, key any) {
	switch k := key.(type) {
	case int:
		var digits [20]byte
		b.Write(strconv.AppendInt(digits[:0], int64(k), 10))
	case string:
		writeEscaped(b, k, stepChars)
	default:
		writeEscaped(b, fmt.Sprint(key), stepChars)
	}
}

// IsEmpty reports whether id is the page's.
func (id ID) IsEmpty() bool { return id.text == "" }

// String returns the id's text.
func (id ID) String() string { return id.text }

// extend returns the id with write's text after its own.
func (id ID) extend(write func(*strings.Builder)) ID {
	if id.buf == nil {
		var b strings.Builder
		b.WriteString(id.text)
		write(&b)
		return ID{text: b.String()}
	}
	b, start := id.buf, id.end-len(id.text)
	if id.end != b.Len() || start < 0 || b.String()[start:id.end] != id.text {
		start = b.Len()
		b.WriteString(id.text) // a sibling, or a stale id: its text goes to the end first
	}
	write(b)
	return ID{text: b.String()[start:], buf: b, end: b.Len()}
}
