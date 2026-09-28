// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package stream_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bilus/live-templ/stream"
)

// names returns a stream of names, each its own DOM id, all inserted.
func names(inserted ...string) *stream.Stream[string] {
	s := stream.New("names", func(name string) string { return name })
	for _, name := range inserted {
		s.Insert(name)
	}
	return s
}

// ids joins the DOM ids a sequence yields.
func ids(seq func(func(string, string) bool)) string {
	var list []string
	for id := range seq {
		list = append(list, id)
	}
	return strings.Join(list, ", ")
}

// TestItemsListsThePendingInserts reads the inserts back in order.
func TestItemsListsThePendingInserts(t *testing.T) {
	if got := ids(names("ada", "grace", "linus").Items()); got != "ada, grace, linus" {
		t.Fatalf("Items yields %s, want ada, grace, linus", got)
	}
}

// TestInsertReplacesAPendingID inserts one id twice and finds it once, where it was.
func TestInsertReplacesAPendingID(t *testing.T) {
	s := stream.New("users", func(u []string) string { return u[0] })
	s.Insert([]string{"1", "ada"})
	s.Insert([]string{"2", "grace"})
	s.Insert([]string{"1", "ada!"})
	var seen []string
	for id, u := range s.Items() {
		seen = append(seen, id+"="+u[1])
	}
	if want := []string{"1=ada!", "2=grace"}; !slices.Equal(seen, want) {
		t.Fatalf("Items yields %v, want %v", seen, want)
	}
}

// TestConsumeDrains finds the batch full and the stream empty.
func TestConsumeDrains(t *testing.T) {
	s := names("ada", "grace")
	batch := s.Consume()
	if got := ids(batch.Items()); got != "ada, grace" {
		t.Fatalf("the batch yields %s, want ada, grace", got)
	}
	if got := ids(s.Items()); got != "" {
		t.Fatalf("the stream still yields %s after Consume", got)
	}
}

// TestBatchStreamNamesTheInserts reads the operations off a batch.
func TestBatchStreamNamesTheInserts(t *testing.T) {
	ops := names("ada", "grace").Consume().Stream()
	if ops.Ref != "names" || len(ops.Inserts) != 2 || ops.Inserts[1].ID != "grace" {
		t.Fatalf("Stream gave %+v, want the ref names and the inserts ada and grace", ops)
	}
}

// TestInsertRejectsAnEmptyID checks the panic on an item without a DOM id.
func TestInsertRejectsAnEmptyID(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("an item with an empty DOM id was inserted")
		}
	}()
	names("")
}
