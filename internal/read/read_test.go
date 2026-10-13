// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package read_test

import (
	"reflect"
	"testing"

	"github.com/bilus/bennu/internal/read"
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

// TestByName asks by kind for types and values, known and unknown.
func TestByName(t *testing.T) {
	if !read.Reads(reflect.Int) || read.Reads(reflect.Uint) {
		t.Fatal("Reads knows the wrong kinds")
	}
	if err := read.Check(reflect.Int, "5"); err != nil {
		t.Fatal(err)
	}
	if read.Check(reflect.Int, "five") == nil || read.Check(reflect.Uint, "1") == nil {
		t.Fatal("Check accepted what it should reject")
	}
}

// sets checks that text reads into a value of T as want.
func sets[T comparable](t *testing.T, text string, want T) {
	t.Helper()
	var got T
	if err := read.Set(reflect.ValueOf(&got).Elem(), text); err != nil || got != want {
		t.Fatalf("Set(%T, %q) = %v, %v, want %v", got, text, got, err, want)
	}
}

// TestSet reads one value of each kind and a named type, and rejects what it cannot set.
func TestSet(t *testing.T) {
	type shade string
	sets(t, "a b", "a b")
	sets(t, "5", 5)
	sets(t, "9", int64(9))
	sets(t, "1.5", 1.5)
	sets(t, "true", true)
	sets(t, "dark", shade("dark"))
	var n int
	if read.Set(reflect.ValueOf(&n).Elem(), "five") == nil {
		t.Fatal("five read as an int")
	}
	if read.Set(reflect.ValueOf(n), "5") == nil {
		t.Fatal("an unsettable value was set")
	}
	var u uint
	if read.Set(reflect.ValueOf(&u).Elem(), "1") == nil {
		t.Fatal("a uint was set")
	}
}

// TestFormat writes one value of each kind and a named type as text, and rejects another kind.
func TestFormat(t *testing.T) {
	type shade string
	type formatCase struct {
		value any
		want  string
	}
	cases := []formatCase{
		{"a b", "a b"}, {5, "5"}, {int64(9), "9"}, {1.5, "1.5"}, {1e21, "1000000000000000000000"},
		{true, "true"}, {shade("dark"), "dark"},
	}
	for _, c := range cases {
		if got, err := read.Format(reflect.ValueOf(c.value)); err != nil || got != c.want {
			t.Fatalf("Format(%v) = %q, %v, want %q", c.value, got, err, c.want)
		}
	}
	if _, err := read.Format(reflect.ValueOf(uint(1))); err == nil {
		t.Fatal("a uint was formatted")
	}
}
