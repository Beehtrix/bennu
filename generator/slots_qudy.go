// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build qudy || generate

package generator

//go:generate qudy -emit g.generate -o slots_qudy_gen.go slots_qudy.go

import "strconv"

// setValue writes the statement that sets slot i to a value.
func setValue(g *liveGenerator, tree string, i int, v value) {
	//`~{tree}.Set(~i, \
	v.write(g)
	//`)
}

func (s textSlot) write(g *liveGenerator) {
	text := g.marked(s.excerpt)
	//`tree.Text(~text)\
}

func (s argSlot) write(g *liveGenerator) {
	arg := g.marked(s.excerpt)
	//`tree.Text(live.Arg[~s.typ.Text](~arg))\
}

func (s urlSlot) write(g *liveGenerator) {
	url := g.marked(s.excerpt)
	//`tree.Text(live.URL(~url))\
}

func (s boolAttrSlot) write(g *liveGenerator) {
	cond := g.marked(s.excerpt)
	attr := strconv.Quote(" " + s.name)
	//`tree.If(~cond, ~attr)\
}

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
