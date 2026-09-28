// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package stream_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bilus/live-templ/internal/testcases"
	"github.com/bilus/live-templ/stream"
	"github.com/bilus/live-templ/tree"
)

// names returns a stream of names, each its own key, all inserted.
func names(inserted ...string) *stream.Stream[string] {
	s := stream.New("names", func(name string) any { return name })
	for _, name := range inserted {
		s.Insert(name)
	}
	return s
}

// ids joins the DOM ids of a sequence.
func ids(seq func(func(string, string) bool)) string {
	var list []string
	for id := range seq {
		list = append(list, id)
	}
	return strings.Join(list, ", ")
}

// TestItemsListsThePendingInserts reads the inserts back in order.
func TestItemsListsThePendingInserts(t *testing.T) {
	if got := ids(names("ada", "grace", "linus").Items()); got != "names-ada, names-grace, names-linus" {
		t.Fatalf("Items yields %s, want names-ada, names-grace, names-linus", got)
	}
}

// TestInsertReplacesAPendingID inserts one key twice and finds one row, in its first place.
func TestInsertReplacesAPendingID(t *testing.T) {
	s := stream.New("users", func(u []string) any { return u[0] })
	s.Insert([]string{"1", "ada"})
	s.Insert([]string{"2", "grace"})
	s.Insert([]string{"1", "ada!"})
	var seen []string
	for id, u := range s.Items() {
		seen = append(seen, id+"="+u[1])
	}
	if want := []string{"users-1=ada!", "users-2=grace"}; !slices.Equal(seen, want) {
		t.Fatalf("Items yields %v, want %v", seen, want)
	}
}

// TestConsumeDrains finds the batch full and the stream empty.
func TestConsumeDrains(t *testing.T) {
	s := names("ada", "grace")
	batch := s.Consume()
	if got := ids(batch.Items()); got != "names-ada, names-grace" {
		t.Fatalf("the batch yields %s, want names-ada, names-grace", got)
	}
	if got := ids(s.Items()); got != "" {
		t.Fatalf("the stream still yields %s after Consume", got)
	}
}

// TestBatchStreamListsTheInserts reads the operations off a batch.
func TestBatchStreamListsTheInserts(t *testing.T) {
	ops := names("ada", "grace").Consume().Stream()
	if ops.Ref != "names" || len(ops.Inserts) != 2 || ops.Inserts[1].ID != "names-grace" {
		t.Fatalf("Stream gave %+v, want the ref names and the inserts of ada and grace", ops)
	}
}

// TestDOMIDs builds the DOM id of each test case's key.
func TestDOMIDs(t *testing.T) {
	type testCase struct{ Name, Stream, Key, ID string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/dom-ids.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			s := stream.New(c.Stream, func(key string) any { return key })
			s.Insert(c.Key)
			if got := ids(s.Items()); got != c.ID {
				t.Errorf("the key %q has the DOM id %q, want %q", c.Key, got, c.ID)
			}
		})
	}
}

// TestInsertTakesAnEmptyKey finds the row of an empty key under the name and a dash.
func TestInsertTakesAnEmptyKey(t *testing.T) {
	if got := ids(names("").Items()); got != "names-" {
		t.Fatalf("Items yields %q, want names-", got)
	}
}

// TestDeleteDropsThePendingInsert deletes an inserted name and finds the delete alone.
func TestDeleteDropsThePendingInsert(t *testing.T) {
	s := names("ada", "grace")
	s.Delete("ada")
	ops := s.Consume().Stream()
	if got := ids(items(ops)); got != "names-grace" || !slices.Equal(ops.Deletes, []string{"names-ada"}) || ops.Reset {
		t.Fatalf("the batch inserts %s and deletes %v, want names-grace and names-ada", got, ops.Deletes)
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
	s.DeleteKey("ada")
	s.Insert("ada")
	ops := s.Consume().Stream()
	if got := ids(items(ops)); got != "names-ada" || len(ops.Deletes) != 0 {
		t.Fatalf("the batch inserts %s and deletes %v, want names-ada and nothing", got, ops.Deletes)
	}
}

// TestResetDropsEverythingPending resets over an insert and a delete and finds the reset's items alone.
func TestResetDropsEverythingPending(t *testing.T) {
	s := names("ada")
	s.DeleteKey("grace")
	s.Reset("linus", "ada")
	if got := ids(s.Items()); got != "names-linus, names-ada" {
		t.Fatalf("Items yields %s, want names-linus, names-ada", got)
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
	s.DeleteKey("grace")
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
	if want := tree.NewInsert("names-ada", -1, 0, false); ops.Inserts[0] != want {
		t.Errorf("the first insert is %+v, want %+v", ops.Inserts[0], want)
	}
	if want := tree.NewInsert("names-grace", 0, -5, true); ops.Inserts[1] != want {
		t.Errorf("the second insert is %+v, want %+v", ops.Inserts[1], want)
	}
}

// TestAtReadsANegativeIndexAsTheEnd finds the position -1 for the index -5.
func TestAtReadsANegativeIndexAsTheEnd(t *testing.T) {
	s := names()
	s.Insert("ada", stream.At(-5))
	if at := s.Consume().Stream().Inserts[0].At; at != -1 {
		t.Fatalf("the insert's position is %d, want -1", at)
	}
}
