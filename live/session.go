// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// sessionClaims is the token's content. Identity only, never view state.
type sessionClaims struct {
	Path    string            `json:"p"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// signSession encodes the claims and signs them with the App's secret.
func signSession(secret []byte, c sessionClaims) (string, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("session claims: %w", err)
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	enc := base64.RawURLEncoding
	return enc.EncodeToString(payload) + "." + enc.EncodeToString(mac.Sum(nil)), nil
}

// verifySession checks the signature and returns the claims it protects.
func verifySession(secret []byte, token string) (sessionClaims, error) {
	var c sessionClaims
	enc := base64.RawURLEncoding
	body, sig, ok := strings.Cut(token, ".")
	if !ok {
		return c, errors.New("malformed session token")
	}
	payload, err := enc.DecodeString(body)
	if err != nil {
		return c, fmt.Errorf("session token payload: %w", err)
	}
	want, err := enc.DecodeString(sig)
	if err != nil {
		return c, fmt.Errorf("session token signature: %w", err)
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	if !hmac.Equal(want, mac.Sum(nil)) {
		return c, errors.New("session token signature mismatch")
	}
	if err := json.Unmarshal(payload, &c); err != nil {
		return c, fmt.Errorf("session token claims: %w", err)
	}
	return c, nil
}
