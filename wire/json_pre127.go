// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package wire

import (
	"bytes"
	"encoding/json"
	"io"
)

// jsonWriter reuses two JSON encoders for the entire payload.
// Both leave HTML unescaped to preserve markup bytes.
type jsonWriter struct {
	b         *bytes.Buffer
	out       *json.Encoder // encodes payload values into b
	scratch   *bytes.Buffer
	toScratch *json.Encoder // encodes row statics into scratch
}

func newJSONWriter(b *bytes.Buffer) *jsonWriter {
	scratch := new(bytes.Buffer)
	return &jsonWriter{b: b, out: rawEncoder(b), scratch: scratch, toScratch: rawEncoder(scratch)}
}

// rawEncoder creates a JSON encoder for w that leaves HTML unescaped.
func rawEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc
}

// write appends v as JSON to the payload without a final newline.
func (w *jsonWriter) write(v any) error {
	if err := w.out.Encode(v); err != nil {
		return err
	}
	w.b.Truncate(w.b.Len() - 1) // discard Encode's final newline
	return nil
}

// text returns v as JSON; the bytes remain valid until the next text call.
func (w *jsonWriter) text(v any) ([]byte, error) {
	w.scratch.Reset()
	if err := w.toScratch.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(w.scratch.Bytes(), []byte("\n")), nil
}
