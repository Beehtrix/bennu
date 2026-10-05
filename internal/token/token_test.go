// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package token_test

import (
	"strings"
	"testing"
	"time"

	"github.com/bilus/bennu/internal/token"
)

// mustSign signs v or stops the test.
func mustSign(t *testing.T, s token.Signer, v any) string {
	t.Helper()
	tok, err := s.Sign(v)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// TestTokenRoundTrip checks a signed payload comes back, and that the token has
// the three parts with the =HS256= header.
func TestTokenRoundTrip(t *testing.T) {
	s := token.Signer{Secret: []byte("k")}
	tok, err := s.Sign(map[string]string{"user": "101"})
	if err != nil {
		t.Fatal(err)
	}
	if parts := strings.Split(tok, "."); len(parts) != 3 || parts[0] != "SFMyNTY" {
		t.Fatalf("token %q, want three parts starting with SFMyNTY", tok)
	}
	var got map[string]string
	if err := s.Verify(tok, &got); err != nil {
		t.Fatal(err)
	}
	if got["user"] != "101" {
		t.Fatalf("payload came back as %v", got)
	}
}

// TestTokenRejections checks every way a token fails: an edit, another secret, a
// missing part, another version, and age.
func TestTokenRejections(t *testing.T) {
	t0 := time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC)
	s := token.Signer{Secret: []byte("k"), MaxAge: time.Hour, Now: func() time.Time { return t0 }}
	tok, err := s.Sign("payload")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	edited := parts[0] + "." + parts[1][:len(parts[1])-2] + "AA." + parts[2]
	tests := []struct {
		name   string
		signer token.Signer
		tok    string
	}{
		{"an edited payload", s, edited},
		{"another secret", token.Signer{Secret: []byte("other"), Now: s.Now}, tok},
		{"a missing part", s, parts[0] + "." + parts[1]},
		{"another version", s, mustSign(t, token.Signer{Secret: s.Secret, Version: 99, Now: s.Now}, "payload")},
		{"an expired token", token.Signer{Secret: s.Secret, MaxAge: s.MaxAge, Now: func() time.Time { return t0.Add(2 * time.Hour) }}, tok},
	}
	for _, tc := range tests {
		var v string
		if err := tc.signer.Verify(tc.tok, &v); err == nil {
			t.Errorf("%s verified", tc.name)
		}
	}
}
