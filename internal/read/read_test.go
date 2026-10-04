// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package read_test

import (
	"testing"

	"github.com/bilus/live-templ/internal/read"
)

// TestFromString reads one value of each type, and rejects a word as an int.
// reads checks that s reads as want.
func reads[T read.Readable](t *testing.T, s string, want T) {
	t.Helper()
	got, err := read.FromString[T](s)
	if err != nil || got != want {
		t.Fatalf("FromString[%T](%q) = %v, %v, want %v", want, s, got, err, want)
	}
}

func TestFromString(t *testing.T) {
	reads(t, "a b", "a b")
	reads(t, "5", 5)
	reads(t, "9", int64(9))
	reads(t, "1.5", 1.5)
	reads(t, "true", true)
	if _, err := read.FromString[int]("five"); err == nil {
		t.Fatal("five read as an int")
	}
}

// TestByName asks by name for types and values, known and unknown.
func TestByName(t *testing.T) {
	if !read.Reads("int") || read.Reads("uint") {
		t.Fatal("Reads knows the wrong types")
	}
	if err := read.Check("int", "5"); err != nil {
		t.Fatal(err)
	}
	if read.Check("int", "five") == nil || read.Check("uint", "1") == nil {
		t.Fatal("Check accepted what it should reject")
	}
}
