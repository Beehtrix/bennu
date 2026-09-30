// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package engine

// sessionToken holds the claims signed into data-phx-session and returned
// by the client on join. It does not contain the view's state.
type sessionToken struct {
	View    string            `json:"v"`
	URL     string            `json:"u"`
	Session map[string]string `json:"s,omitempty"`
}

// staticToken holds the claims signed into data-phx-static for a join.
// Its view name must match the name in the session token.
type staticToken struct {
	View string `json:"v"`
}

// SignView returns signed session and static tokens for the dead render.
// Both name the view; the session token also holds url and session.
func (e *Engine) SignView(name, url string, session map[string]string) (sessionTok, staticTok string, err error) {
	sessionTok, err = e.signer.Sign(sessionToken{View: name, URL: url, Session: session})
	if err != nil {
		return "", "", err
	}
	staticTok, err = e.signer.Sign(staticToken{View: name})
	if err != nil {
		return "", "", err
	}
	return sessionTok, staticTok, nil
}
