// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livectx_test

import (
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bilus/bennu/internal/livectx"
	"github.com/bilus/bennu/internal/testcases"
	"pgregory.net/rapid"
)

// pathCase is a test case of TestPathValue.
type pathCase struct{ Pattern, Path, Name, Want string }

// TestPathValue checks PathValue's answer for each test case.
func TestPathValue(t *testing.T) {
	for _, c := range testcases.Read[pathCase](t, "testdata/testcases/path-values.yaml") {
		lv := livectx.New(t.Context(), c.Pattern, &url.URL{Path: c.Path}, nil, true)
		if got := lv.PathValue(c.Name); got != c.Want {
			t.Errorf("PathValue(%q) over %q and %q = %q, want %q", c.Name, c.Pattern, c.Path, got, c.Want)
		}
	}
}

// TestWithIDQualifiesThePath checks WithID adds # and its id after the path,
// and leaves its receiver as it was.
func TestWithIDQualifiesThePath(t *testing.T) {
	page := livectx.New(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	box := page.WithField("Box")
	if got := box.WithID("x").ID().String(); got != "Box#x" {
		t.Fatalf("WithID after a field gave %q, want Box#x", got)
	}
	if got := page.WithID("x").ID().String(); got != "#x" {
		t.Fatalf("WithID on the page gave %q, want #x", got)
	}
	if page.ID().String() != "" || box.ID().String() != "Box" {
		t.Fatalf("WithID changed its receiver: page %q, box %q", page.ID(), box.ID())
	}
}

// TestWithIDKeepsSiblingsApart checks two qualifiers of one path keep their own ids.
func TestWithIDKeepsSiblingsApart(t *testing.T) {
	page := livectx.New(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	box := page.WithField("Box")
	a, b := box.WithID("a"), box.WithID("b")
	if a.ID().String() != "Box#a" || b.ID().String() != "Box#b" {
		t.Fatalf("the siblings got %q and %q, want Box#a and Box#b", a.ID(), b.ID())
	}
}

// TestWithinReplacesTheID checks Within on a component's lv.
func TestWithinReplacesTheID(t *testing.T) {
	page := livectx.New(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	id, err := livectx.ParseID("Box.Inner")
	if err != nil {
		t.Fatal(err)
	}
	if got := livectx.Within(page.WithField("Box"), id).ID().String(); got != "Box.Inner" {
		t.Fatalf("Within gave %q, want Box.Inner", got)
	}
}

// TestWithIDEscapesTheID checks each id's text, and that ParseID accepts it.
func TestWithIDEscapesTheID(t *testing.T) {
	type testCase struct{ Description, ID, ExpectedText string }
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	for _, c := range testcases.Read[testCase](t, "testdata/testcases/with-id.yaml") {
		t.Run(c.Description, func(t *testing.T) {
			got := page.WithID(c.ID).ID().String()
			if got != c.ExpectedText {
				t.Errorf("WithID(%q) gave %q, want %q", c.ID, got, c.ExpectedText)
			}
			if _, err := livectx.ParseID(got); err != nil {
				t.Errorf("ParseID rejects %q: %v", got, err)
			}
		})
	}
}

// TestWithIDKeepsEveryIDApart checks two different ids never share a text.
func TestWithIDKeepsEveryIDApart(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	id := rapid.Custom(func(rt *rapid.T) string {
		return string(rapid.SliceOf(rapid.SampledFrom([]byte("a02356ABDF%/:?&=[\r\n\x00\xff"))).Draw(rt, "bytes"))
	})
	rapid.Check(t, func(rt *rapid.T) {
		a, b := id.Draw(rt, "a"), id.Draw(rt, "b")
		text := page.WithID(a).ID().String()
		if a != b && text == page.WithID(b).ID().String() {
			rt.Fatalf("WithID(%q) and WithID(%q) both gave %q", a, b, text)
		}
		if _, err := livectx.ParseID(text); err != nil {
			rt.Fatalf("ParseID rejects %q: %v", text, err)
		}
		if !browserSafe(text) {
			rt.Fatalf("WithID(%q) gave %q, with a control character, an invalid byte or a leading bracket", a, text)
		}
	})
}

// browserSafe reports a text without control characters, invalid UTF-8 or a leading bracket.
func browserSafe(s string) bool {
	control := func(r rune) bool { return r < 0x20 || r == 0x7f }
	return utf8.ValidString(s) && !strings.HasPrefix(s, "[") && !strings.ContainsFunc(s, control)
}

// TestWithIDEscapesControlsAndInvalidBytes checks escapes of control characters and invalid UTF-8 bytes.
func TestWithIDEscapesControlsAndInvalidBytes(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	for id, want := range map[string]string{
		"a\rb": "#a%0Db", "a\nb": "#a%0Ab", "x\x00y": "#x%00y", "a\x7fb": "#a%7Fb",
		"\xff": "#%FF", "\uFFFD": "#\uFFFD", "é": "#é",
	} {
		if got := page.WithID(id).ID().String(); got != want {
			t.Errorf("WithID(%q) gave %q, want %q", id, got, want)
		}
	}
}

// step is a test's step of a path: a field, a method's result or a key.
type step struct {
	kind byte // 'f' a field, 'c' a method, 'k' a key
	arg  any
}

func field(name string) step { return step{'f', name} }
func call(name string) step  { return step{'c', name} }
func key(k any) step         { return step{'k', k} }

// walk applies each step's With method to lv.
func walk(lv livectx.Ctx, steps ...step) livectx.Ctx {
	for _, s := range steps {
		switch s.kind {
		case 'f':
			lv = lv.WithField(s.arg.(string))
		case 'c':
			lv = lv.WithCall(s.arg.(string))
		default:
			lv = lv.WithKey(s.arg)
		}
	}
	return lv
}

// TestWithFieldWritesThePath checks the text of each path, escapes included.
func TestWithFieldWritesThePath(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	for _, c := range []struct {
		steps []step
		want  string
	}{
		{[]step{field("Items"), key(3)}, "Items[3]"},
		{[]step{field("Rows"), key(1), field("Cells"), key(7)}, "Rows[1].Cells[7]"},
		{[]step{field("Rows"), key(1), field("Others"), key(7)}, "Rows[1].Others[7]"},
		{[]step{key(3)}, ".[3]"},
		{[]step{call("Visible"), key(3)}, "Visible()[3]"},
		{[]step{field("Rows"), key("1][2")}, "Rows[1%5D%5B2]"},
		{[]step{field("Items"), key("a.b(c)#d")}, "Items[a%2Eb%28c%29%23d]"},
		{[]step{field("Items"), key("")}, "Items[%]"},
		{[]step{field("Items[1:]"), key(2)}, "Items%5B1%3A%5D[2]"},
		{nil, ""},
	} {
		if got := walk(page, c.steps...).ID().String(); got != c.want {
			t.Errorf("the steps %v gave %q, want %q", c.steps, got, c.want)
		}
	}
	if got := page.WithID("Box").WithField("Items").WithKey(3).ID().String(); got != "#Box.Items[3]" {
		t.Errorf("a path after an id gave %q, want #Box.Items[3]", got)
	}
}

// TestWithFieldKeepsEveryPathApart checks two different paths never share a text.
func TestWithFieldKeepsEveryPathApart(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	text := rapid.Custom(func(rt *rapid.T) string {
		return string(rapid.SliceOf(rapid.SampledFrom([]byte("a0123456789ABCDEF%/:?&=.[]()#\r\x00\xff"))).Draw(rt, "bytes"))
	})
	one := rapid.Custom(func(rt *rapid.T) step {
		return step{rapid.SampledFrom([]byte("fck")).Draw(rt, "kind"), text.Draw(rt, "text")}
	})
	path := rapid.SliceOfN(one, 1, 4)
	rapid.Check(t, func(rt *rapid.T) {
		a, b := path.Draw(rt, "a"), path.Draw(rt, "b")
		at := walk(page, a...).ID().String()
		if !reflect.DeepEqual(a, b) && at == walk(page, b...).ID().String() {
			rt.Fatalf("the steps %v and %v both gave %q", a, b, at)
		}
		if _, err := livectx.ParseID(at); err != nil {
			rt.Fatalf("ParseID rejects %q: %v", at, err)
		}
		if !browserSafe(at) {
			rt.Fatalf("the steps %v gave %q, with a control character, an invalid byte or a leading bracket", a, at)
		}
	})
}

// TestASiblingKeepsItsText checks paths that share a prefix keep their own texts.
func TestASiblingKeepsItsText(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	row := page.WithField("Rows").WithKey(1)
	cells := row.WithField("Cells").WithKey(7)
	others := row.WithField("Others").WithKey(7)
	more := row.WithField("Cells").WithKey(8)
	for _, c := range []struct {
		lv   livectx.Ctx
		want string
	}{{row, "Rows[1]"}, {cells, "Rows[1].Cells[7]"}, {others, "Rows[1].Others[7]"}, {more, "Rows[1].Cells[8]"}} {
		if got := c.lv.ID().String(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

// TestAnIDOutsideARenderExtends checks a Ctx built without New still builds paths.
func TestAnIDOutsideARenderExtends(t *testing.T) {
	var lv livectx.Ctx
	if got := lv.WithField("Left").WithKey(2).ID().String(); got != "Left[2]" {
		t.Fatalf("the path gave %q, want Left[2]", got)
	}
}

// TestAChainAllocatesNothing checks a row's path costs no allocation once the builder has grown.
func TestAChainAllocatesNothing(t *testing.T) {
	page := livectx.New(t.Context(), "/b", &url.URL{Path: "/b"}, nil, true)
	if n := testing.AllocsPerRun(100, func() { page.WithField("Rows").WithKey("a").WithField("Cells").WithKey("b") }); n != 0 {
		t.Fatalf("a four-step chain made %v allocations, want none", n)
	}
}

// TestNextStreamRefCountsPerPage counts a page's refs across its nested components.
func TestNextStreamRefCountsPerPage(t *testing.T) {
	page := livectx.New(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	refs := []string{page.NextStreamRef(), page.WithID("Left").NextStreamRef(), page.NextStreamRef()}
	if want := []string{"0", "1", "2"}; !slices.Equal(refs, want) {
		t.Errorf("the page's refs are %v, want %v", refs, want)
	}
	other := livectx.New(t.Context(), "/board", &url.URL{Path: "/board"}, nil, true)
	if got := other.NextStreamRef(); got != "0" {
		t.Errorf("another page's first ref is %q, want 0", got)
	}
}
