// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package token signs JSON payloads: three base64url parts joined by
// dots, a protected header, the payload, and an HMAC-SHA256 signature over
// the first two. The payload is readable by
// anyone who decodes it; the signature stops edits, and a maximum age
// stops old tokens.
package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// header is the protected part: the algorithm's name.
const header = "HS256"

// version is the envelope's current version. A token of another version
// is outdated, however well signed, which is how a payload change retires
// every token minted before it.
const version = 1

// Signer signs and verifies tokens with one secret. MaxAge zero means a
// token never expires. Version zero means the package's current version.
// Now stands in for time.Now when set.
type Signer struct {
	Secret  []byte
	MaxAge  time.Duration
	Version int
	Now     func() time.Time
}

// envelope wraps the payload with the time of signing, for the age check.
type envelope struct {
	Version  int             `json:"vsn"`
	Data     json.RawMessage `json:"data"`
	SignedAt int64           `json:"signed_at"`
}

func (s Signer) version() int {
	if s.Version != 0 {
		return s.Version
	}
	return version
}

func (s Signer) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// mac is the HMAC-SHA256 over the header and the payload, joined.
func (s Signer) mac(signed string) []byte {
	m := hmac.New(sha256.New, s.Secret)
	m.Write([]byte(signed))
	return m.Sum(nil)
}

// Sign encodes v with the current time and signs it.
func (s Signer) Sign(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("token: payload: %w", err)
	}
	payload, err := json.Marshal(envelope{Version: s.version(), Data: data, SignedAt: s.now().Unix()})
	if err != nil {
		return "", fmt.Errorf("token: envelope: %w", err)
	}
	enc := base64.RawURLEncoding
	signed := enc.EncodeToString([]byte(header)) + "." + enc.EncodeToString(payload)
	return signed + "." + enc.EncodeToString(s.mac(signed)), nil
}

// Verify checks tok's signature and age, then decodes its payload into v.
func (s Signer) Verify(tok string, v any) error {
	enc := base64.RawURLEncoding
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return errors.New("token: malformed")
	}
	if got, err := enc.DecodeString(parts[0]); err != nil || string(got) != header {
		return errors.New("token: unknown header")
	}
	want, err := enc.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("token: signature: %w", err)
	}
	if !hmac.Equal(want, s.mac(parts[0]+"."+parts[1])) {
		return errors.New("token: signature mismatch")
	}
	payload, err := enc.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("token: payload: %w", err)
	}
	var e envelope
	if err := json.Unmarshal(payload, &e); err != nil {
		return fmt.Errorf("token: envelope: %w", err)
	}
	if e.Version != s.version() {
		return errors.New("token: outdated")
	}
	if s.MaxAge > 0 && s.now().Sub(time.Unix(e.SignedAt, 0)) > s.MaxAge {
		return errors.New("token: expired")
	}
	if err := json.Unmarshal(e.Data, v); err != nil {
		return fmt.Errorf("token: payload: %w", err)
	}
	return nil
}
