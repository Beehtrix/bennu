package cssq_test

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bilus/bennu/pkg/cssq"
)

// page is the document of most cases of TestDocument_Select. The attribute
// k names each element in the expectations. The comment and the script
// hold text in the form of elements, and no element.
const page = `<!doctype html>
<section k="s1">
  <div k="d1" id="top" class="box">
    <p k="p1" class="x">a<br k="br1">b</p>
    <div k="d2" class="box inner">
      <p k="p2" class="x y">c</p>
      <span k="sp1"><p k="p3" class="y">d</p></span>
    </div>
  </div>
  <!-- <p k="no1"> -->
  <script k="sc1">if (a < b) { s = "<p k='no2'>"; }</script>
</section>
<P k="p4" id="last" class="X">e</P>
`

func TestParseSelector(t *testing.T) {
	for _, s := range []string{
		"div", "DIV", "#a", ".x", "div#a.x.y", ".x#a", "#item-1", "._x",
		"div p", "div > p", "div>p", " div  >  p ", "a b > c d", "div\np",
	} {
		if _, err := cssq.ParseSelector(s); err != nil {
			t.Errorf("ParseSelector(%q): %v", s, err)
		}
	}
}

func TestParseSelector_Errors(t *testing.T) {
	for _, s := range []string{
		"", "   ", "*", "div, p", "a + b", "a ~ b", "[id]", "a:hover", "div.x:first-child",
		"div >", "> div", "div > > p", "#", ".", "div#", "div..x", "#a.", "#1a", ".2",
	} {
		_, err := cssq.ParseSelector(s)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(s)) {
			t.Errorf("ParseSelector(%q) gives the error %v, want one with the selector", s, err)
		}
	}
}

func TestParseHTML(t *testing.T) {
	cases := []struct{ name, src string }{
		{"nothing", ""},
		{"a text alone", "hello"},
		{"a doctype and a page", "<!DOCTYPE html>\n<html><body><p>x</p></body></html>"},
		{"a comment with tags in it", "<!-- <p> </div> -->"},
		{"the forms of a void element", "<br><br/><br /><BR>"},
		{"void elements with attributes", `<img src="a.png" alt=x><input disabled>`},
		{"a self-closing element", "<span/>"},
		{"the text of a script and a style", "<script>if (a < b) { s = '</p>'; }</script><style>p > b {}</style>"},
		{"a > in an attribute's value", `<p title="a > b">x</p>`},
		{"a start tag in upper case", "<DIV>x</div>"},
		{"an element inside one of its kind", "<div><div>x</div></div>"},
		{"line breaks inside a start tag", "<p\n  id=\"a\"\n  class='x'\n>x</p>"},
		{"a > and character references in a text", "<p>1 > 0 &amp; &lt;b&gt;</p>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := cssq.ParseHTML(c.src); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseHTML_Errors(t *testing.T) {
	cases := []struct {
		name, src string
		at        string // the line and column of the error
	}{
		{"an element without its end tag", "<p>x", "1:1"},
		{"the end tag of another element", "<div>\n  <p>x</div>", "2:7"},
		{"an end tag without its element", "</p>", "1:1"},
		{"the end tag of a void element", "<br></br>", "1:5"},
		{"the end tag of a void element alone", "</br>", "1:1"},
		{"two elements that overlap", "<p><b>x</p></b>", "1:8"},
		{"a value without its closing quote", `<p id="a>x</p>`, "1:1"},
		{"a start tag without its >", `<p id="a"`, "1:1"},
		{"a comment without its end", "x<!-- y", "1:2"},
		{"a script without its end tag", "<script>a < b", "1:1"},
		{"a < at the start of no tag", "<p>a < b</p>", "1:6"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := cssq.ParseHTML(c.src)
			if want := "cssq: " + c.at + ": "; err == nil || !strings.HasPrefix(err.Error(), want) {
				t.Fatalf("got the error %v, want one that starts with %q", err, want)
			}
		})
	}
}

func TestDocument_Select(t *testing.T) {
	cases := []struct {
		name     string
		src      string // empty for page
		selector string
		want     []string // the values of k, in document order
	}{
		{"a tag", "", "p", []string{"p1", "p2", "p3", "p4"}},
		{"a tag in upper case", "", "P", []string{"p1", "p2", "p3", "p4"}},
		{"an element inside one of its kind", "", "div div", []string{"d2"}},
		{"descendants", "", "div p", []string{"p1", "p2", "p3"}},
		{"children", "", "div > p", []string{"p1", "p2"}},
		{"children without spaces", "", "div>p", []string{"p1", "p2"}},
		{"two ancestors of one tag", "", "div div p", []string{"p2", "p3"}},
		{"a child of a farther ancestor", "", "section > div p", []string{"p1", "p2", "p3"}},
		{"a chain of children", "", "#top > div > span > p", []string{"p3"}},
		{"classes on a chain of children", "", ".box > .box > p", []string{"p2"}},
		{"no child of that kind", "", "section > p", nil},
		{"a class", "", ".x", []string{"p1", "p2"}},
		{"a class in another case", "", ".X", []string{"p4"}},
		{"two classes", "", "p.x.y", []string{"p2"}},
		{"two classes in another order", "", ".y.x", []string{"p2"}},
		{"an id", "", "#top", []string{"d1"}},
		{"a tag, an id and a class", "", "p#last.X", []string{"p4"}},
		{"an id of no element", "", "#nope", nil},
		{"an id on another tag", "", "span#top", nil},
		{"a void element", "", "br", []string{"br1"}},
		{"a void element as a child", "", "p > br", []string{"br1"}},
		{"a void element as a descendant", "", "#top br", []string{"br1"}},
		{"an element inside a void element", "", "br p", nil},
		{"a script", "", "script", []string{"sc1"}},
		{"an element outside the text", "", "html", nil},
		{"spaces around the selector", "", "  p  ", []string{"p1", "p2", "p3", "p4"}},
		{"the children of a self-closing element", `<span k="s"/><b k="b">x</b>`, "span b", nil},
		{"an element after a self-closing one", `<span k="s"/><b k="b">x</b>`, "b", []string{"b"}},
		{"nesting as written, which a browser would change", `<p k="1"><p k="2">x</p></p>`, "p > p", []string{"2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := mustParseHTML(t, cmp.Or(c.src, page))
			var got []string
			for _, e := range doc.Select(mustParseSelector(t, c.selector)) {
				k, _ := e.Attr("k")
				got = append(got, k)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("%q selects %q, want %q", c.selector, got, c.want)
			}
		})
	}
}

func TestDocument_Select_ZeroValues(t *testing.T) {
	if got := (cssq.Document{}).Select(mustParseSelector(t, "p")); len(got) != 0 {
		t.Errorf("a zero Document selects %d elements", len(got))
	}
	if got := mustParseHTML(t, "<p>x</p>").Select(cssq.Selector{}); len(got) != 0 {
		t.Errorf("a zero Selector selects %d elements", len(got))
	}
}

func TestElement_Tag(t *testing.T) {
	for src, want := range map[string]string{"<DIV>x</DIV>": "div", "<br>": "br", "<Span>x</span>": "span"} {
		if got := only(t, src, want).Tag(); got != want {
			t.Errorf("%s: got %q, want %q", src, got, want)
		}
	}
}

// attributed is an element with every form of an attribute: quotes of
// both kinds, no quotes, no value, character references and a repeat.
const attributed = `<p id="a" class='x  y' data-n=3 hidden title="a &amp; b &#34;q&#34;" ID="z">x</p>`

func TestElement_Attr(t *testing.T) {
	e := only(t, attributed, "p")
	cases := []struct {
		name, want string
		ok         bool
	}{
		{"id", "a", true},
		{"ID", "a", true},
		{"class", "x  y", true},
		{"data-n", "3", true},
		{"hidden", "", true},
		{"title", `a & b "q"`, true},
		{"missing", "", false},
	}
	for _, c := range cases {
		if got, ok := e.Attr(c.name); got != c.want || ok != c.ok {
			t.Errorf("Attr(%q) = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestElement_Attributes(t *testing.T) {
	e := only(t, attributed, "p")
	want := []cssq.Attribute{
		{Name: "id", Value: "a"},
		{Name: "class", Value: "x  y"},
		{Name: "data-n", Value: "3"},
		{Name: "hidden", Value: ""},
		{Name: "title", Value: `a & b "q"`},
	}
	got := e.Attributes()
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	got[0].Value = "changed"
	if v, _ := e.Attr("id"); v != "a" {
		t.Errorf("a change of the returned list changes the element: id is %q", v)
	}
}

// rangeCases are elements, each with the text of its outer and its inner
// range.
var rangeCases = []struct {
	name, src, selector string
	outer, inner        string
}{
	{"an element with a void child", "<p>a<br>b</p>", "p", "<p>a<br>b</p>", "a<br>b"},
	{"a void element", "<p>a<br>b</p>", "br", "<br>", ""},
	{"a void element with a slash", "<p><br/></p>", "br", "<br/>", ""},
	{"a void element with a space and a slash", "<p><br /></p>", "br", "<br />", ""},
	{"a self-closing element", "<span/><b>x</b>", "span", "<span/>", ""},
	{"a > in an attribute's value", `<p title="a>b">x</p>`, "p", `<p title="a>b">x</p>`, "x"},
	{"the inner of two elements of one kind", "<div><div>in</div></div>", "div > div", "<div>in</div>", "in"},
	{"character references as written", "<p>a &amp; b</p>", "p", "<p>a &amp; b</p>", "a &amp; b"},
	{"the text of a script", "<script>a < b</script>", "script", "<script>a < b</script>", "a < b"},
	{"an element on a later line", "<ul>\n  <li>1</li>\n</ul>", "li", "<li>1</li>", "1"},
	{"an end tag in another case", "<DIV>x</div>", "div", "<DIV>x</div>", "x"},
}

func TestElement_Outer(t *testing.T) {
	for _, c := range rangeCases {
		t.Run(c.name, func(t *testing.T) {
			if got := textOf(t, c.src, only(t, c.src, c.selector).Outer()); got != c.outer {
				t.Errorf("Outer covers %q, want %q", got, c.outer)
			}
		})
	}
}

func TestElement_Inner(t *testing.T) {
	for _, c := range rangeCases {
		t.Run(c.name, func(t *testing.T) {
			e := only(t, c.src, c.selector)
			if got := textOf(t, c.src, e.Inner()); got != c.inner {
				t.Errorf("Inner covers %q, want %q", got, c.inner)
			}
			if c.inner == "" && e.Inner() != (cssq.Range{Start: e.Outer().End, End: e.Outer().End}) {
				t.Errorf("Inner is %v for the outer range %v, want an empty range at its end", e.Inner(), e.Outer())
			}
		})
	}
}

func TestElement_InnerHTML(t *testing.T) {
	for _, c := range rangeCases {
		t.Run(c.name, func(t *testing.T) {
			if got := only(t, c.src, c.selector).InnerHTML(); got != c.inner {
				t.Errorf("InnerHTML is %q, want %q", got, c.inner)
			}
		})
	}
}

func TestElement_ZeroValue(t *testing.T) {
	var e cssq.Element
	if e.Tag() != "" || e.InnerHTML() != "" || len(e.Attributes()) != 0 {
		t.Errorf("a zero Element has the tag %q, the inner HTML %q and %d attributes", e.Tag(), e.InnerHTML(), len(e.Attributes()))
	}
	var zero cssq.Range
	if e.Outer() != zero || e.Inner() != zero {
		t.Errorf("a zero Element has the ranges %v and %v", e.Outer(), e.Inner())
	}
	if v, ok := e.Attr("id"); v != "" || ok {
		t.Errorf("a zero Element has the id %q, %v", v, ok)
	}
}

// fatalT is what the helpers need of *testing.T and *rapid.T.
type fatalT interface {
	Helper()
	Fatalf(format string, args ...any)
}

func mustParseHTML(t fatalT, src string) cssq.Document {
	t.Helper()
	doc, err := cssq.ParseHTML(src)
	if err != nil {
		t.Fatalf("ParseHTML: %v in\n%s", err, src)
	}
	return doc
}

func mustParseSelector(t fatalT, s string) cssq.Selector {
	t.Helper()
	sel, err := cssq.ParseSelector(s)
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	return sel
}

// only returns the one element of the source matching the selector.
func only(t *testing.T, src, selector string) cssq.Element {
	t.Helper()
	found := mustParseHTML(t, src).Select(mustParseSelector(t, selector))
	if len(found) != 1 {
		t.Fatalf("%q selects %d elements in %s, want 1", selector, len(found), src)
	}
	return found[0]
}

// textOf returns the part of the source in the range.
func textOf(t *testing.T, src string, s cssq.Range) string {
	t.Helper()
	if s.Start < 0 || s.Start > s.End || s.End > len(src) {
		t.Fatalf("the range %v lies outside the source of %d bytes", s, len(src))
	}
	return src[s.Start:s.End]
}
