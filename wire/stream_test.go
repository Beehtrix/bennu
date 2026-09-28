// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"testing"

	"github.com/bilus/live-templ/tree"
	"github.com/bilus/live-templ/wire"
)

// streamed gives a list its stream operations, one insert per row.
func streamed(l *tree.List) *tree.List {
	inserts := make([]tree.Insert, len(l.Keys))
	for i, id := range l.Keys {
		inserts[i] = tree.NewInsert(id)
	}
	l.Stream = tree.NewStream("users", inserts, nil, false)
	return l
}

// TestRenderedStreamListsTheInserts checks a streamed list writes its ref and one insert per row.
func TestRenderedStreamListsTheInserts(t *testing.T) {
	got, err := wire.Rendered(inList(streamed(rows(t, `["<li>","</li>"]`, `[["users-1","a"],["users-2","b"]]`))))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<ul>","</ul>"],"0":{"s":["<li>","</li>"],"k":{"0":{"0":"a"},"1":{"0":"b"},"kc":2},"stream":["users",[["users-1",-1,null,null],["users-2",-1,null,null]],[]]}}`
	if string(got) != want {
		t.Errorf("Rendered gave %s, want %s", got, want)
	}
}

// TestStreamDiffSendsTheRowsWhole checks a stream's diff carries every row, and an idle stream nothing.
func TestStreamDiffSendsTheRowsWhole(t *testing.T) {
	idle := inList(streamed(rows(t, `["<li>","</li>"]`, `[]`)))
	next := inList(streamed(rows(t, `["<li>","</li>"]`, `[["users-1","a"]]`)))
	change, _ := tree.Compare(idle, next)
	got, err := wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":{"k":{"0":{"0":"a"},"kc":1},"stream":["users",[["users-1",-1,null,null]],[]]}}`; string(got) != want {
		t.Errorf("diff encoded %s, want %s", got, want)
	}
	change, _ = tree.Compare(next, idle)
	if got, err := wire.Diff(change); err != nil || string(got) != "{}" {
		t.Errorf("an idle stream encoded %s, %v, want {}", got, err)
	}
}

// TestStreamWritesDeletesAndReset checks the deleted ids and the reset flag, with and without rows.
func TestStreamWritesDeletesAndReset(t *testing.T) {
	l := rows(t, `["<li>","</li>"]`, `[["users-1","a"]]`)
	l.Stream = tree.NewStream("users", []tree.Insert{tree.NewInsert("users-1")}, []string{"users-2"}, true)
	got, err := wire.Rendered(inList(l))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<ul>","</ul>"],"0":{"s":["<li>","</li>"],"k":{"0":{"0":"a"},"kc":1},"stream":["users",[["users-1",-1,null,null]],["users-2"],true]}}`
	if string(got) != want {
		t.Errorf("Rendered gave %s, want %s", got, want)
	}
	deleting := rows(t, `["<li>","</li>"]`, `[]`)
	deleting.Stream = tree.NewStream("users", nil, []string{"users-1"}, false)
	change, _ := tree.Compare(inList(l), inList(deleting))
	got, err = wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":{"k":{"kc":0},"stream":["users",[],["users-1"]]}}`; string(got) != want {
		t.Errorf("diff encoded %s, want %s", got, want)
	}
}
