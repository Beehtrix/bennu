package exp

import (
	"github.com/bilus/live-templ/live"
	"github.com/bilus/live-templ/stream"
)

type User struct {
	ID   int
	Name string
}

type T struct {
	Users *stream.Stream[User]
}

// Toggle returns the error of its load.
func (t *T) Toggle(lv live.Ctx, id int) error { return nil }
