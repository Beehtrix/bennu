// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package stream_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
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

// TestDeleteDropsThePendingInsert deletes an inserted name and finds the delete alone.
func TestDeleteDropsThePendingInsert(t *testing.T) {
	s := names("ada", "grace")
	s.Delete("ada")
	ops := s.Consume().Stream()
	if got := ids(items(ops)); got != "grace" || !slices.Equal(ops.Deletes, []string{"ada"}) || ops.Reset {
		t.Fatalf("the batch inserts %s and deletes %v, want grace and ada", got, ops.Deletes)
	}
}

// items yields the inserts of a stream's operations as a sequence.
func items(ops *tree.Stream) func(func(string, string) bool) {
	return func(yield func(string, string) bool) {
		for _, in := range ops.Inserts {
			if !yield(in.ID, in.ID) {
				return
			}
		}
	}
}

// TestInsertDropsThePendingDelete inserts a deleted name and finds the insert alone.
func TestInsertDropsThePendingDelete(t *testing.T) {
	s := names()
	s.DeleteID("ada")
	s.Insert("ada")
	ops := s.Consume().Stream()
	if got := ids(items(ops)); got != "ada" || len(ops.Deletes) != 0 {
		t.Fatalf("the batch inserts %s and deletes %v, want ada and nothing", got, ops.Deletes)
	}
}

// TestResetDropsEverythingPending resets over an insert and a delete and finds the reset's items alone.
func TestResetDropsEverythingPending(t *testing.T) {
	s := names("ada")
	s.DeleteID("grace")
	s.Reset("linus", "ada")
	if got := ids(s.Items()); got != "linus, ada" {
		t.Fatalf("Items yields %s, want linus, ada", got)
	}
	ops := s.Consume().Stream()
	if !ops.Reset || len(ops.Deletes) != 0 || len(ops.Inserts) != 2 {
		t.Fatalf("the batch is %+v, want a reset with two inserts and no delete", ops)
	}
}

// TestConsumeClearsTheOperations finds a second batch empty after a reset and a delete.
func TestConsumeClearsTheOperations(t *testing.T) {
	s := names()
	s.Reset("ada")
	s.DeleteID("grace")
	s.Consume()
	if ops := s.Consume().Stream(); !ops.Empty() {
		t.Fatalf("the second batch is %+v, want nothing", ops)
	}
}

// TestInsertOptionsReachTheOperations reads the placement of two inserts off the batch.
func TestInsertOptionsReachTheOperations(t *testing.T) {
	s := names("ada")
	s.Insert("grace", stream.At(0), stream.Limit(-5), stream.UpdateOnly())
	ops := s.Consume().Stream()
	if want := tree.NewInsert("ada", -1, 0, false); ops.Inserts[0] != want {
		t.Errorf("the first insert is %+v, want %+v", ops.Inserts[0], want)
	}
	if want := tree.NewInsert("grace", 0, -5, true); ops.Inserts[1] != want {
		t.Errorf("the second insert is %+v, want %+v", ops.Inserts[1], want)
	}
}

// TestAtRejectsAPositionBelowTheEnd checks the panic on a position under -1.
func TestAtRejectsAPositionBelowTheEnd(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("At accepted the position -2")
		}
	}()
	stream.At(-2)
}
