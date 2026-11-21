package cssq

import "fmt"

// ParseSelector reads a selector of tags, ids and classes, joined by spaces or >.
func ParseSelector(s string) (Selector, error) {
	i := skipSpace(s, 0)
	if i == len(s) {
		return Selector{}, fmt.Errorf("cssq: the selector %q is empty", s)
	}
	var sel Selector
	for {
		c, end, err := readCompound(s, i)
		if err != nil {
			return Selector{}, err
		}
		sel.compounds = append(sel.compounds, c)
		next := skipSpace(s, end)
		if next == len(s) {
			return sel, nil
		}
		child := s[next] == '>'
		if child {
			next = skipSpace(s, next+1)
			if next == len(s) {
				return Selector{}, fmt.Errorf("cssq: the selector %q ends with >", s)
			}
		}
		sel.child = append(sel.child, child)
		i = next
	}
}

// readCompound reads the compound at the offset, and returns the offset
// after it: at the end, at white space or at >.
func readCompound(s string, at int) (compound, int, error) {
	var c compound
	i := at
	if isLetter(s[i]) {
		j := i
		for j < len(s) && isNameByte(s[j]) {
			j++
		}
		c.tag, i = asciiLower(s[i:j]), j
	}
	for i < len(s) && (s[i] == '#' || s[i] == '.') {
		end := nameEnd(s, i+1)
		if end == i+1 {
			return compound{}, 0, fmt.Errorf("cssq: the selector %q has no name after %q at %d", s, s[i], i+1)
		}
		if s[i] == '#' {
			c.ids = append(c.ids, s[i+1:end])
		} else {
			c.classes = append(c.classes, s[i+1:end])
		}
		i = end
	}
	if i == at || i < len(s) && !isSpace(s[i]) && s[i] != '>' {
		return compound{}, 0, fmt.Errorf("cssq: the selector %q has the unsupported %q at %d", s, s[i], i+1)
	}
	return c, i, nil
}

// nameEnd returns the offset after the id's or class's name at i, or i for
// none. A name starts with a letter, an _, or a - before either of them or
// another -, and goes on with letters, digits, _ and -.
func nameEnd(s string, i int) int {
	first := func(c byte) bool { return isLetter(c) || c == '_' }
	switch {
	case i < len(s) && first(s[i]):
	case i+1 < len(s) && s[i] == '-' && (first(s[i+1]) || s[i+1] == '-'):
	default:
		return i
	}
	j := i + 1
	for j < len(s) && (isNameByte(s[j]) || s[j] == '_') {
		j++
	}
	return j
}
