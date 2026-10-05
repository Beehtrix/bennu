// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package tree_test

import (
	"testing"

	"github.com/bilus/bennu/internal/tree"
)

// streamed returns a page with a streamed list, one raw row per id.
func streamed(t *testing.T, ids ...string) *tree.Tree {
	t.Helper()
	inserts := make([]tree.Insert, len(ids))
	for i, id := range ids {
		inserts[i] = tree.NewInsert(id, -1, 0, false)
	}
	l := tree.NewStreamList([]string{"<li>", "</li>"}, tree.NewStreamOps("users", inserts, nil, false))
	for _, id := range ids {
		row := l.Row()
		row.Set(0, tree.Raw(id))
		if err := row.Add(id); err != nil {
			t.Fatal(err)
		}
	}
	page := tree.New([]string{"<ul>", "</ul>"})
	page.Set(0, l)
	return page
}

// TestCompareSendsAStreamsRowsWhole checks a stream's diff holds every row and the operations.
func TestCompareSendsAStreamsRowsWhole(t *testing.T) {
	change, changed := tree.Compare(streamed(t, "a"), streamed(t, "b", "c"))
	if !changed {
		t.Fatal("a stream with inserts pending was no change")
	}
	d, ok := change.(tree.Diff)[0].(tree.ListDiff)
	if !ok {
		t.Fatalf("the list's change is %T, want a ListDiff", change.(tree.Diff)[0])
	}
	if len(d.Rows) != 2 || d.Count != 2 || d.Stream == nil || len(d.Stream.Inserts) != 2 {
		t.Fatalf("the diff has %d rows, count %d and %v, want both rows and two inserts", len(d.Rows), d.Count, d.Stream)
	}
}

// TestCompareSkipsAnIdleStream checks a render with nothing pending is no change.
func TestCompareSkipsAnIdleStream(t *testing.T) {
	if _, changed := tree.Compare(streamed(t, "a"), streamed(t)); changed {
		t.Fatal("an idle stream was a change")
	}
}

// TestCompareSendsADeleteWithoutRows checks a render with a delete alone is a change without rows.
func TestCompareSendsADeleteWithoutRows(t *testing.T) {
	deleting := tree.New([]string{"<ul>", "</ul>"})
	deleting.Set(0, tree.NewStreamList([]string{"<li>", "</li>"}, tree.NewStreamOps("users", nil, []string{"a"}, false)))
	change, changed := tree.Compare(streamed(t, "a"), deleting)
	if !changed {
		t.Fatal("a delete was no change")
	}
	if d := change.(tree.Diff)[0].(tree.ListDiff); len(d.Rows) != 0 || d.Count != 0 || len(d.Stream.Deletes) != 1 {
		t.Fatalf("the diff is %+v, want no rows and one delete", d)
	}
}
