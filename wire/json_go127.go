// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build go1.27

package wire

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
)

// jsonWriter writes JSON with jsontext, which escapes no HTML, so markup
// keeps its bytes.
type jsonWriter struct {
	b       *bytes.Buffer
	scratch []byte
}

func newJSONWriter(b *bytes.Buffer) *jsonWriter { return &jsonWriter{b: b} }

// write writes v, a string or a list of strings, as JSON to the payload.
func (w *jsonWriter) write(v any) error {
	out, err := appendJSON(w.b.AvailableBuffer(), v)
	if err != nil {
		return err
	}
	w.b.Write(out)
	return nil
}

// text returns v, a string or a list of strings, as JSON, valid until the
// next call.
func (w *jsonWriter) text(v any) ([]byte, error) {
	out, err := appendJSON(w.scratch[:0], v)
	if err != nil {
		return nil, err
	}
	w.scratch = out
	return out, nil
}

// appendJSON appends v, a string or a list of strings, as JSON.
func appendJSON(dst []byte, v any) ([]byte, error) {
	switch v := v.(type) {
	case string:
		return appendString(dst, v), nil
	case []string:
		dst = append(dst, '[')
		for i, s := range v {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendString(dst, s)
		}
		return append(dst, ']'), nil
	}
	return nil, fmt.Errorf("wire: internal error: no JSON for a %T", v)
}

// appendString appends s as a JSON string. jsontext replaces invalid UTF-8
// with U+FFFD and reports it, where encoding/json replaces it silently, so
// the report is dropped.
func appendString(dst []byte, s string) []byte {
	out, _ := jsontext.AppendQuote(dst, s)
	return out
}
