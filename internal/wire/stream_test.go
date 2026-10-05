// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package wire_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/bennu/internal/testcases"
	"github.com/bilus/bennu/internal/tree"
	"github.com/bilus/bennu/internal/wire"
)

// streamed builds a streamed list from JSON, with one insert per row.
func streamed(t *testing.T, statics, rows string) *tree.List {
	t.Helper()
	keyed := decode[[][]string](t, rows)
	inserts := make([]tree.Insert, len(keyed))
	for i, row := range keyed {
		inserts[i] = tree.NewInsert(row[0], -1, 0, false)
	}
	return fill(t, tree.NewStreamList(decode[[]string](t, statics), tree.NewStreamOps("users", inserts, nil, false)), rows)
}

// TestRenderedStreamListsTheInserts checks a streamed list writes its ref and one insert per row.
func TestRenderedStreamListsTheInserts(t *testing.T) {
	got, err := wire.Rendered(inList(streamed(t, `["<li>","</li>"]`, `[["users-1","a"],["users-2","b"]]`)))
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
	idle := inList(streamed(t, `["<li>","</li>"]`, `[]`))
	next := inList(streamed(t, `["<li>","</li>"]`, `[["users-1","a"]]`))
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
	s := tree.NewStreamOps("users", []tree.Insert{tree.NewInsert("users-1", -1, 0, false)}, []string{"users-2"}, true)
	l := fill(t, tree.NewStreamList([]string{"<li>", "</li>"}, s), `[["users-1","a"]]`)
	got, err := wire.Rendered(inList(l))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":["<ul>","</ul>"],"0":{"s":["<li>","</li>"],"k":{"0":{"0":"a"},"kc":1},"stream":["users",[["users-1",-1,null,null]],["users-2"],true]}}`
	if string(got) != want {
		t.Errorf("Rendered gave %s, want %s", got, want)
	}
	deleting := tree.NewStreamList([]string{"<li>", "</li>"}, tree.NewStreamOps("users", nil, []string{"users-1"}, false))
	change, _ := tree.Compare(inList(l), inList(deleting))
	got, err = wire.Diff(change)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"0":{"k":{"kc":0},"stream":["users",[],["users-1"]]}}`; string(got) != want {
		t.Errorf("diff encoded %s, want %s", got, want)
	}
}

// TestStreamInserts checks the array the wire writes for each insert.
func TestStreamInserts(t *testing.T) {
	type testCase struct{ Name, At, Limit, UpdateOnly, Wire string }
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/stream-inserts.yaml") {
		t.Run(c.Name, func(t *testing.T) {
			at, err := strconv.Atoi(c.At)
			if err != nil {
				t.Fatal(err)
			}
			limit, err := strconv.Atoi(c.Limit)
			if err != nil {
				t.Fatal(err)
			}
			s := tree.NewStreamOps("users", []tree.Insert{tree.NewInsert("a", at, limit, c.UpdateOnly == "true")}, nil, false)
			l := fill(t, tree.NewStreamList([]string{"<li>", "</li>"}, s), `[["a","a"]]`)
			got, err := wire.Rendered(inList(l))
			if err != nil {
				t.Fatal(err)
			}
			if want := `"stream":["users",[` + c.Wire + `],[]]`; !strings.Contains(string(got), want) {
				t.Errorf("Rendered gave %s, want it to hold %s", got, want)
			}
		})
	}
}
