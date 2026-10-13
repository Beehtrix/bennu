// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package stream_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/stream"
)

// names returns a stream of names, each its own key, all inserted.
func names(inserted ...string) *stream.Stream[string] {
	s := stream.New("names", func(name string) any { return name })
	for _, name := range inserted {
		s.Insert(name)
	}
	return s
}

// counter supplies test stream references and collects warning messages.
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

// Warn appends the message to the test's warning list.
func (c *counter) Warn(msg string, _ ...any) { c.warned = append(c.warned, msg) }

// ids lists the DOM ids of a sequence.
func ids(seq func(func(string, string) bool)) []string {
	var list []string
	for id := range seq {
		list = append(list, id)
	}
	return list
}

func TestItemsListsThePendingInsertsInOrder(t *testing.T) {
	if got := ids(names("ada", "grace", "linus").Items()); !slices.Equal(got, []string{"names-ada", "names-grace", "names-linus"}) {
		t.Fatalf("Items yields %q, want the insert order preserved: names-ada, names-grace, names-linus", got)
	}
}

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
		t.Fatalf("Items yields %q, want %q because streams keep the latest of the values inserted under the same key", seen, want)
	}
}

func TestConsumeDrains(t *testing.T) {
	s := names("ada", "grace")
	batch := s.Consume(newCounter())
	if got := ids(batch.Items()); !slices.Equal(got, []string{"names-ada", "names-grace"}) {
		t.Fatalf("the batch yields %q, want the stream's inserts: names-ada, names-grace", got)
	}
	if got := ids(s.Items()); len(got) != 0 {
		t.Fatalf("the stream still yields %q after Consume, want nothing because Consume moves the pending operations into the batch", got)
	}
}

func TestBatchStreamListsTheLatestFirst(t *testing.T) {
	s := names("ada", "grace")
	s.DeleteKey("linus")
	s.DeleteKey("alan")
	ops := s.Consume(newCounter()).Ops()
	if got := ids(items(ops)); ops.Ref != "0" || !slices.Equal(got, []string{"names-grace", "names-ada"}) {
		t.Errorf("Stream gave the ref %q and the inserts %q, want 0 and grace before ada because a batch lists its inserts latest first", ops.Ref, got)
	}
	if want := []string{"names-alan", "names-linus"}; !slices.Equal(ops.Deletes, want) {
		t.Errorf("Stream gave the deletes %q, want %q because a batch lists its deletes latest first", ops.Deletes, want)
	}
}

func TestConsumeTakesARefOnce(t *testing.T) {
	page := newCounter()
	s := names("ada")
	first := s.Consume(page).Ops().Ref
	s.Insert("grace")
	if second := s.Consume(page).Ops().Ref; first != "0" || second != "0" {
		t.Fatalf("the two batches have the refs %q and %q, want 0 twice because a stream gets its ref at the first consume and keeps it", first, second)
	}
}

func TestStreamsOfOneNameTakeTwoRefs(t *testing.T) {
	page := newCounter()
	first := names("ada").Consume(page).Ops().Ref
	if second := names("ada").Consume(page).Ops().Ref; first != "0" || second != "1" {
		t.Fatalf("the two streams have the refs %q and %q, want 0 and 1 because two streams of a page never share a ref, even under one name", first, second)
	}
}

func TestBatchStreamKeepsEveryInsertOfAnID(t *testing.T) {
	ops := names("ada", "grace", "ada").Consume(newCounter()).Ops()
	if got := ids(items(ops)); !slices.Equal(got, []string{"names-ada", "names-grace", "names-ada"}) {
		t.Fatalf("Stream gave the inserts %q, want ada, grace and ada because a batch keeps every insert and the client decides the outcome", got)
	}
}

func TestDOMIDs(t *testing.T) {
	type testCase struct{ Name, Stream, Key, ID string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/dom-ids.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			s := stream.New(c.Stream, func(key string) any { return key })
			s.Insert(c.Key)
			if got := ids(s.Items()); !slices.Equal(got, []string{c.ID}) {
				t.Errorf("the key %q has the DOM id %q, want %q because the id is the stream's name, a dash and the key as written", c.Key, got, c.ID)
			}
		})
	}
}

func TestInsertTakesAnEmptyKey(t *testing.T) {
	if got := ids(names("").Items()); !slices.Equal(got, []string{"names-"}) {
		t.Fatalf("Items yields %q, want names- because every key gives an id, the empty key included", got)
	}
}

func TestDeleteKeepsThePendingInsert(t *testing.T) {
	s := names("ada", "grace")
	s.Delete("ada")
	if got := ids(s.Items()); !slices.Equal(got, []string{"names-ada", "names-grace"}) {
		t.Errorf("Items yields %q, want names-ada, names-grace because the stream records every call until the render", got)
	}
	ops := s.Consume(newCounter()).Ops()
	if got := ids(items(ops)); !slices.Equal(got, []string{"names-grace", "names-ada"}) || !slices.Equal(ops.Deletes, []string{"names-ada"}) || ops.Reset {
		t.Errorf("the batch inserts %q and deletes %q, want grace and ada, and ada because an insert and a delete of one id leave its row on the page", got, ops.Deletes)
	}
}

// items yields the inserts of a stream's operations as a sequence.
func items(ops stream.Ops) func(func(string, string) bool) {
	return func(yield func(string, string) bool) {
		for _, in := range ops.Inserts {
			if !yield(in.ID, in.ID) {
				return
			}
		}
	}
}

func TestInsertKeepsThePendingDelete(t *testing.T) {
	s := names()
	s.DeleteKey("ada")
	s.Insert("ada")
	ops := s.Consume(newCounter()).Ops()
	if got := ids(items(ops)); !slices.Equal(got, []string{"names-ada"}) || !slices.Equal(ops.Deletes, []string{"names-ada"}) {
		t.Fatalf("the batch inserts %q and deletes %q, want ada in both because an insert and a delete of one id leave its row on the page", got, ops.Deletes)
	}
}

func TestResetKeepsThePendingOperations(t *testing.T) {
	s := names("ada")
	s.DeleteKey("grace")
	s.Reset([]string{"linus", "ada"})
	if got := ids(s.Items()); !slices.Equal(got, []string{"names-linus", "names-ada"}) {
		t.Errorf("Items yields %q, want names-linus, names-ada because an id has one row, at the place of its latest insert", got)
	}
	ops := s.Consume(newCounter()).Ops()
	if got := ids(items(ops)); !ops.Reset || !slices.Equal(got, []string{"names-ada", "names-linus", "names-ada"}) {
		t.Errorf("the batch resets %v and inserts %q, want a reset with ada, linus and ada because the client applies the reset first, so the inserts before it still count", ops.Reset, got)
	}
	if want := []string{"names-grace"}; !slices.Equal(ops.Deletes, want) {
		t.Errorf("the batch deletes %q, want %q because the client applies the reset first, so the deletes before it still count", ops.Deletes, want)
	}
}

func TestResetOptionsReachEveryInsert(t *testing.T) {
	s := names()
	s.Reset([]string{"ada", "grace"}, stream.At(0), stream.Limit(-5))
	ops := s.Consume(newCounter()).Ops()
	want := []stream.Insert{{ID: "names-grace", At: 0, Limit: -5, UpdateOnly: false}, {ID: "names-ada", At: 0, Limit: -5, UpdateOnly: false}}
	if !slices.Equal(ops.Inserts, want) {
		t.Fatalf("the batch inserts %+v, want %+v because Reset gives every item the options of the call", ops.Inserts, want)
	}
}

func TestConsumeClearsTheOperations(t *testing.T) {
	s := names()
	s.Reset([]string{"ada"})
	s.DeleteKey("grace")
	s.Consume(newCounter())
	if ops := s.Consume(newCounter()).Ops(); !ops.Empty() {
		t.Fatalf("the second batch is %+v, want nothing because Consume moves the pending operations into the first batch", ops)
	}
}

func TestInsertOptionsReachTheOperations(t *testing.T) {
	s := names("ada")
	s.Insert("grace", stream.At(0), stream.Limit(-5), stream.UpdateOnly())
	ops := s.Consume(newCounter()).Ops()
	if want := (stream.Insert{ID: "names-grace", At: 0, Limit: -5, UpdateOnly: true}); ops.Inserts[0] != want {
		t.Errorf("the latest insert is %+v, want %+v because the batch keeps the options of each insert", ops.Inserts[0], want)
	}
	if want := (stream.Insert{ID: "names-ada", At: -1, Limit: 0, UpdateOnly: false}); ops.Inserts[1] != want {
		t.Errorf("the first insert is %+v, want %+v because an insert without options goes to the end, with no limit", ops.Inserts[1], want)
	}
}

func TestAtKeepsAPositionBelowTheEnd(t *testing.T) {
	s := names()
	s.Insert("ada", stream.At(-5))
	if at := s.Consume(newCounter()).Ops().Inserts[0].At; at != -5 {
		t.Errorf("the insert's position is %d, want -5 because the stream records every index as given", at)
	}
}

func TestConsumeWarnsBelowMinusOne(t *testing.T) {
	s := stream.New("rows", func(n int) any { return n })
	s.Insert(1, stream.At(-2))
	s.Insert(2)
	refs := newCounter()
	s.Consume(refs)
	if want := []string{"stream: the client adds no row for a position below -1"}; !slices.Equal(refs.warned, want) {
		t.Fatalf("Consume warned %q, want %q, one warning per insert at a position below -1", refs.warned, want)
	}
}
