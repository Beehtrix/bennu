// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package stream_test

import (
	"bytes"
	"log/slog"
	"slices"
	"strconv"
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

// counter counts a page's refs for a test, and keeps its warnings.
type counter struct {
	next   int
	warned []string
}

func newCounter() *counter { return &counter{} }

// NextStreamRef returns the count as text and counts on.
func (c *counter) NextStreamRef() string {
	c.next++
	return strconv.Itoa(c.next - 1)
}

// Warn keeps the warning's message.
func (c *counter) Warn(msg string, _ ...any) { c.warned = append(c.warned, msg) }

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

// TestItemsShowTheLatestInsertOfAnID inserts one key twice and finds its latest item, last.
func TestItemsShowTheLatestInsertOfAnID(t *testing.T) {
	s := stream.New("users", func(u []string) any { return u[0] })
	s.Insert([]string{"1", "ada"})
	s.Insert([]string{"2", "grace"})
	s.Insert([]string{"1", "ada!"})
	var seen []string
	for id, u := range s.Items() {
		seen = append(seen, id+"="+u[1])
	}
	if want := []string{"users-2=grace", "users-1=ada!"}; !slices.Equal(seen, want) {
		t.Fatalf("Items yields %v, want %v", seen, want)
	}
}

// TestConsumeDrains finds the batch full and the stream empty.
func TestConsumeDrains(t *testing.T) {
	s := names("ada", "grace")
	batch := s.Consume(newCounter())
	if got := ids(batch.Items()); got != "names-ada, names-grace" {
		t.Fatalf("the batch yields %s, want names-ada, names-grace", got)
	}
	if got := ids(s.Items()); got != "" {
		t.Fatalf("the stream still yields %s after Consume", got)
	}
}

// TestBatchStreamListsTheLatestFirst reads the inserts and the deletes off a batch.
func TestBatchStreamListsTheLatestFirst(t *testing.T) {
	s := names("ada", "grace")
	s.DeleteKey("linus")
	s.DeleteKey("alan")
	ops := s.Consume(newCounter()).Stream()
	if got := ids(items(ops)); ops.Ref != "0" || got != "names-grace, names-ada" {
		t.Errorf("Stream gave the ref %s and the inserts %s, want 0 and grace before ada", ops.Ref, got)
	}
	if want := []string{"names-alan", "names-linus"}; !slices.Equal(ops.Deletes, want) {
		t.Errorf("Stream gave the deletes %v, want %v", ops.Deletes, want)
	}
}

// TestConsumeTakesARefOnce consumes a stream twice and finds one ref in both batches.
func TestConsumeTakesARefOnce(t *testing.T) {
	page := newCounter()
	s := names("ada")
	first := s.Consume(page).Stream().Ref
	s.Insert("grace")
	if second := s.Consume(page).Stream().Ref; first != "0" || second != "0" {
		t.Fatalf("the two batches have the refs %q and %q, want 0 twice", first, second)
	}
}

// TestStreamsOfOneNameTakeTwoRefs consumes two streams of one name on one page.
func TestStreamsOfOneNameTakeTwoRefs(t *testing.T) {
	page := newCounter()
	first := names("ada").Consume(page).Stream().Ref
	if second := names("ada").Consume(page).Stream().Ref; first != "0" || second != "1" {
		t.Fatalf("the two streams have the refs %q and %q, want 0 and 1", first, second)
	}
}

// TestBatchStreamKeepsEveryInsertOfAnID finds both inserts of one id in the batch.
func TestBatchStreamKeepsEveryInsertOfAnID(t *testing.T) {
	ops := names("ada", "grace", "ada").Consume(newCounter()).Stream()
	if got := ids(items(ops)); got != "names-ada, names-grace, names-ada" {
		t.Fatalf("Stream gave the inserts %s, want ada, grace and ada", got)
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

// TestDeleteKeepsThePendingInsert deletes an inserted name and finds both operations.
func TestDeleteKeepsThePendingInsert(t *testing.T) {
	s := names("ada", "grace")
	s.Delete("ada")
	if got := ids(s.Items()); got != "names-ada, names-grace" {
		t.Errorf("Items yields %s, want names-ada, names-grace", got)
	}
	ops := s.Consume(newCounter()).Stream()
	if got := ids(items(ops)); got != "names-grace, names-ada" || !slices.Equal(ops.Deletes, []string{"names-ada"}) || ops.Reset {
		t.Errorf("the batch inserts %s and deletes %v, want grace and ada, and ada", got, ops.Deletes)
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

// TestInsertKeepsThePendingDelete inserts a deleted name and finds both operations.
func TestInsertKeepsThePendingDelete(t *testing.T) {
	s := names()
	s.DeleteKey("ada")
	s.Insert("ada")
	ops := s.Consume(newCounter()).Stream()
	if got := ids(items(ops)); got != "names-ada" || !slices.Equal(ops.Deletes, []string{"names-ada"}) {
		t.Fatalf("the batch inserts %s and deletes %v, want ada in both", got, ops.Deletes)
	}
}

// TestResetKeepsThePendingOperations resets after an insert and a delete and finds both.
func TestResetKeepsThePendingOperations(t *testing.T) {
	s := names("ada")
	s.DeleteKey("grace")
	s.Reset([]string{"linus", "ada"})
	if got := ids(s.Items()); got != "names-linus, names-ada" {
		t.Errorf("Items yields %s, want names-linus, names-ada", got)
	}
	ops := s.Consume(newCounter()).Stream()
	if got := ids(items(ops)); !ops.Reset || got != "names-ada, names-linus, names-ada" {
		t.Errorf("the batch resets %v and inserts %s, want a reset with ada, linus and ada", ops.Reset, got)
	}
	if want := []string{"names-grace"}; !slices.Equal(ops.Deletes, want) {
		t.Errorf("the batch deletes %v, want %v", ops.Deletes, want)
	}
}

// TestResetOptionsReachEveryInsert resets with a position and a limit and reads both inserts.
func TestResetOptionsReachEveryInsert(t *testing.T) {
	s := names()
	s.Reset([]string{"ada", "grace"}, stream.At(0), stream.Limit(-5))
	ops := s.Consume(newCounter()).Stream()
	want := []tree.Insert{tree.NewInsert("names-grace", 0, -5, false), tree.NewInsert("names-ada", 0, -5, false)}
	if !slices.Equal(ops.Inserts, want) {
		t.Fatalf("the batch inserts %+v, want %+v", ops.Inserts, want)
	}
}

// TestConsumeClearsTheOperations finds a second batch empty after a reset and a delete.
func TestConsumeClearsTheOperations(t *testing.T) {
	s := names()
	s.Reset([]string{"ada"})
	s.DeleteKey("grace")
	s.Consume(newCounter())
	if ops := s.Consume(newCounter()).Stream(); !ops.Empty() {
		t.Fatalf("the second batch is %+v, want nothing", ops)
	}
}

// TestInsertOptionsReachTheOperations reads the placement of two inserts off the batch.
func TestInsertOptionsReachTheOperations(t *testing.T) {
	s := names("ada")
	s.Insert("grace", stream.At(0), stream.Limit(-5), stream.UpdateOnly())
	ops := s.Consume(newCounter()).Stream()
	if want := tree.NewInsert("names-grace", 0, -5, true); ops.Inserts[0] != want {
		t.Errorf("the latest insert is %+v, want %+v", ops.Inserts[0], want)
	}
	if want := tree.NewInsert("names-ada", -1, 0, false); ops.Inserts[1] != want {
		t.Errorf("the first insert is %+v, want %+v", ops.Inserts[1], want)
	}
}

// TestAtKeepsAPositionBelowTheEnd finds the position -5 in the batch, and a warning in the log.
func TestAtKeepsAPositionBelowTheEnd(t *testing.T) {
	var log bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(before)
	s := names()
	s.Insert("ada", stream.At(-5))
	if at := s.Consume(newCounter()).Stream().Inserts[0].At; at != -5 {
		t.Errorf("the insert's position is %d, want -5", at)
	}
	if !strings.Contains(log.String(), "level=WARN") || !strings.Contains(log.String(), "at=-5") {
		t.Errorf("the log has %q, want a warning with the position -5", log.String())
	}
}

// TestConsumeWarnsBelowMinusOne checks one warning per insert at a position below -1.
func TestConsumeWarnsBelowMinusOne(t *testing.T) {
	t.Skip("HOLE(4): warn through refs for each insert at a position below -1")
	s := stream.New("rows", func(n int) any { return n })
	s.Insert(1, stream.At(-2))
	s.Insert(2)
	refs := newCounter()
	s.Consume(refs)
	if want := []string{"stream: the client adds no row for a position below -1"}; !slices.Equal(refs.warned, want) {
		t.Fatalf("Consume warned %q, want %q", refs.warned, want)
	}
}
