// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package component

import (
	"fmt"
	"log/slog"
	"strings"
)

// KeySegment formats a row's key as an id segment, with the structural characters escaped.
func KeySegment(key any) string {
	return keyEscaper.Replace(fmt.Sprint(key))
}

// keyEscaper percent-encodes the characters an id or a row id reads as structure.
var keyEscaper = strings.NewReplacer("%", "%25", "/", "%2F", ":", "%3A", "[", "%5B", "]", "%5D")

// RowKeys reads the keys out of a row id, or nil for another segment.
func RowKeys(segment, name string) []string {
	rest, ok := strings.CutPrefix(segment, name)
	if !ok || rest == "" {
		return nil
	}
	var keys []string
	for rest != "" {
		if !strings.HasPrefix(rest, "[") {
			return nil
		}
		key, after, closed := strings.Cut(rest[1:], "]")
		if !closed {
			return nil
		}
		keys = append(keys, key)
		rest = after
	}
	return keys
}

// MatchKey evaluates of under a recover and compares its escaped value with key.
func MatchKey(key string, of func() any) (matched bool) {
	defer func() {
		if r := recover(); r != nil {
			slog.Debug("live: a row's key panicked in the dispatch walk", "key", key, "panic", r)
		}
	}()
	return KeySegment(of()) == key
}
