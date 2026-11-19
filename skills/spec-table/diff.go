package main

import "strings"

// Line represents one unchanged, deleted, or added line in a diff.
type Line struct {
	Kind string // Kind identifies context, deletion, or addition as ctx, del, or add.
	Text string
}

// diffLines compares b against a linewise, ignoring leading and trailing whitespace when matching.
func diffLines(a, b string) []Line {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	same := func(i, j int) bool { return strings.TrimSpace(x[i]) == strings.TrimSpace(y[j]) }
	n, m := len(x), len(y)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if same(i, j) {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []Line
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case same(i, j):
			out = append(out, Line{"ctx", y[j]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, Line{"del", x[i]})
			i++
		default:
			out = append(out, Line{"add", y[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, Line{"del", x[i]})
	}
	for ; j < m; j++ {
		out = append(out, Line{"add", y[j]})
	}
	return out
}
