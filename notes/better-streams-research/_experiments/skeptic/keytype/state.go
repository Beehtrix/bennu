package exp

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
)

// UserID is a named key type.
type UserID int

type User struct {
	ID   UserID
	Name string
}

type T struct {
	Users *stream.Stream[User]
}

// Toggle takes the row's key in its own type.
func (t *T) Toggle(lv live.Ctx, id UserID) {}
