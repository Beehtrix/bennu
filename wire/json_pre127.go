// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build !go1.27

package wire

import (
	"bytes"
	"encoding/json"
	"io"
)

// jsonWriter writes JSON with encoding/json's HTML escaping off, so markup
// keeps its bytes. Its two encoders serve a whole payload.
type jsonWriter struct {
	b         *bytes.Buffer
	out       *json.Encoder // writes to b
	scratch   *bytes.Buffer
	toScratch *json.Encoder // writes to scratch
}

func newJSONWriter(b *bytes.Buffer) *jsonWriter {
	scratch := new(bytes.Buffer)
	return &jsonWriter{b: b, out: rawEncoder(b), scratch: scratch, toScratch: rawEncoder(scratch)}
}

// rawEncoder returns an encoder writing to w with HTML escaping off.
func rawEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc
}

// write writes v as JSON to the payload.
func (w *jsonWriter) write(v any) error {
	if err := w.out.Encode(v); err != nil {
		return err
	}
	w.b.Truncate(w.b.Len() - 1) // Encode ends each value with a newline
	return nil
}

// text returns v as JSON, valid until the next call.
func (w *jsonWriter) text(v any) ([]byte, error) {
	w.scratch.Reset()
	if err := w.toScratch.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(w.scratch.Bytes(), []byte("\n")), nil
}
