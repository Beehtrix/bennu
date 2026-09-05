// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import "fmt"

// gensym numbers the locals inside one generated function. Every
// generated name ends in _g and a number, a suffix livegen reserves for
// itself.
type gensym struct{ counts map[string]int }

func newScope() *gensym { return &gensym{counts: make(map[string]int)} }

// fresh generates the next name for base: t_g1, then t_g2.
func (s *gensym) fresh(base string) string {
	s.counts[base]++
	return fmt.Sprintf("%s_g%d", base, s.counts[base])
}
