// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package message_test

import (
	"testing"

	"github.com/bilus/bennu/internal/message"
	"github.com/bilus/bennu/internal/target"
)

// TestNewEventDropsAKeyWithoutValues checks that Value reports an empty list
// as absent and Values omits its key.
func TestNewEventDropsAKeyWithoutValues(t *testing.T) {
	e := message.NewEvent(target.Method{}, map[string][]string{"id": {}, "name": {"Ada"}})
	if _, ok := e.Value("id"); ok {
		t.Fatal("an empty list has a value")
	}
	if got := e.Values(); len(got) != 1 || got["name"] != "Ada" {
		t.Fatalf("the values are %v, want name alone", got)
	}
}
