// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build qudy || generate

package generator

//go:generate qudy -emit g.generate -o slots_qudy_gen.go slots_qudy.go

func (s componentSlot) set(g *liveGenerator, sc *gensym, tree string, i int) {
	qudyGensym := sc.fresh
	renderTree := renderTreeFuncName(s.callee)
	args := g.marked(s.excerpt)
	//`child#, err# := ~renderTree(~args)
	//`if err# != nil {
	//`	return nil, err#
	//`}
	//`~{tree}.Set(~i, child#)
}
