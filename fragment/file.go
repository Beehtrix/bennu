// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fragment

import (
	"fmt"
	"iter"
	"strings"
)

// File represents a single source file containing fragments, such as the one you
// saw below.
type File struct {
	fragments map[string]Fragment
}

func newFile(fragments map[string]Fragment) File {
	return File{fragments: fragments}
}

// Parse takes the contents of a file, along with its name, for error reporting
// purposes, and parses it into a File. Each fragment must have a unique name.
func Parse(filename string, src []byte) (File, error) {
	fragments := map[string]Fragment{}
	for f, line := range fragmentsOf(string(src)) {
		if _, twice := fragments[f.name]; twice {
			return File{}, fmt.Errorf("%s:%d: fragment %s is declared twice", filename, line, f.name)
		}
		fragments[f.name] = f
	}
	return newFile(fragments), nil
}

// Fragment lets you look up a fragment by its name.
func (f File) Fragment(name string) (Fragment, error) {
	frag, ok := f.fragments[name]
	if !ok {
		return Fragment{}, fmt.Errorf("no fragment %s", name)
	}
	return frag, nil
}

// MustFragment is the fragment with the name, and panics without one.
func (f File) MustFragment(name string) Fragment {
	frag, err := f.Fragment(name)
	if err != nil {
		panic(err)
	}
	return frag
}

// fragmentsOf is each fragment of a fragments file, with the line of its header.
func fragmentsOf(src string) iter.Seq2[Fragment, int] {
	return func(yield func(Fragment, int) bool) {
		var body []string
		name, line, inHeader := "", 0, false
		for i, text := range strings.Split(src, "\n") {
			switch {
			case strings.HasPrefix(text, "///") && inHeader:
				continue
			case strings.HasPrefix(text, "///"):
				if line > 0 && !yield(New(name, templateOf(body)), line) {
					return
				}
				name, line, body, inHeader = firstWord(strings.TrimPrefix(text, "///")), i+1, nil, true
			default:
				inHeader = false
				body = append(body, text)
			}
		}
		if line > 0 {
			yield(New(name, templateOf(body)), line)
		}
	}
}

// templateOf is a header's lines as text, without the blank lines around them.
func templateOf(body []string) string {
	return strings.TrimSpace(strings.Join(body, "\n"))
}

// firstWord is the first word of a text, or an empty text without one.
func firstWord(text string) string {
	if words := strings.Fields(text); len(words) > 0 {
		return words[0]
	}
	return ""
}
