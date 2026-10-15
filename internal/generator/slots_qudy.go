// Code generated from BOOK.org by make tangle. DO NOT EDIT.

//go:build qudy || generate

package generator

//go:generate qudy -runtime -emit g.generate -o slots_qudy_gen.go slots_qudy.go

// setValue writes the statement that sets slot i to a value.
func setValue(g *liveGenerator, tree string, i int, v value) {
	//`~{tree}.Set(~i, \
	v.write(g)
	//`)
}

func (s textSlot) write(g *liveGenerator) {
	text := g.marked(s.excerpt)
	//`livegen.Text(~text)\
}

func (s argSlot) write(g *liveGenerator) {
	arg := g.marked(s.excerpt)
	//`livegen.Text(livegen.Arg[~s.typ.Text](~arg))\
}

func (s handlerSlot) write(g *liveGenerator) {
	lv, key, sig := s.call.lv, s.call.key, s.call.sig
	method := g.marked(s.call.method)
	//`livegen.Text(livegen.On(~lv, ~"key, livegen.Method[~sig](~method)))\
}

func (s urlSlot) write(g *liveGenerator) {
	url := g.marked(s.excerpt)
	//`livegen.Text(livegen.URL(~url))\
}

func (s boolAttrSlot) write(g *liveGenerator) {
	cond := g.marked(s.excerpt)
	attr := " " + s.name
	//`livegen.If(~cond, ~"attr)\
}

// set writes the class list once, for the style slot and the attribute's slot.
//
//	<a class={ class } href={ href }>x</a>
//	^          ^^^^^  the classes, in slot i inside the quotes; slot s.style sits in front of the element
//	style_qd2, names_qd3 := livegen.ClassAttr(lv, []any{class}...)
//	t_qd1.Set(0, style_qd2)
//	t_qd1.Set(1, livegen.Text(names_qd3))
func (s classSlot) set(g *liveGenerator, tree string, i int) {
	classes := g.marked(s.excerpt)
	//`style#, names# := livegen.ClassAttr(~{s.lv}, []any{~classes}...)
	//`~{tree}.Set(~{s.style}, style#)
	//`~{tree}.Set(~i, livegen.Text(names#))
}

func (s styleAttrSlot) set(g *liveGenerator, tree string, i int) {
	values := g.marked(s.excerpt)
	//`style#, err# := livegen.Style(~values)
	//`if err# != nil {
	//`	return nil, err#
	//`}
	//`~{tree}.Set(~i, livegen.Text(style#))
}

// set writes the scripts' slot before the element and each call's slot.
//
//	<button id="hello" onclick={ greet(g.Name) }>hello</button>
//	^                            ^^^^^^^^^^^^^  the call; its own slot c.at sits inside the quotes
//	slot i, in front of the element
//	script_qd2 := templ.ComponentScript(greet(g.Name))
//	t_qd1.Set(0, livegen.Scripts(lv, script_qd2))
//	t_qd1.Set(1, livegen.Raw(script_qd2.Call))
func (s scriptsSlot) set(g *liveGenerator, tree string, i int) {
	names := make([]string, len(s.calls))
	for k, c := range s.calls {
		names[k] = qudyGensym("script")
		name, value := names[k], g.marked(c.excerpt)
		//`~name := templ.ComponentScript(~value)
	}
	//`~{tree}.Set(~i, livegen.Scripts(~{s.lv}, ~@names))
	for k, c := range s.calls {
		name := names[k]
		//`~{tree}.Set(~{c.at}, livegen.Raw(~{name}.Call))
	}
}

func (s componentSlot) set(g *liveGenerator, tree string, i int) {
	renderTree := renderTreeFuncName(s.callee)
	args := g.marked(s.excerpt)
	//`child#, err# := ~renderTree(~args)
	//`if err# != nil {
	//`	return nil, err#
	//`}
	//`~{tree}.Set(~i, child#)
}

func (s plainSlot) set(g *liveGenerator, tree string, i int) {
	call := g.marked(s.excerpt)
	//`markup#, err# := livegen.Markup(~{s.lv}, ~call)
	//`if err# != nil {
	//`	return nil, err#
	//`}
	//`~{tree}.Set(~i, markup#)
}

func (s loopSlot) set(g *liveGenerator, tree string, i int) {
	row, rows := qudyGensym("row"), qudyGensym("rows")
	header := g.marked(s.excerpt)
	statics := g.statics.ref(s.statics)
	if s.stream != "" {
		batch := qudyGensym("batch")
		header = s.header(header, batch)
		//`~batch := ~{s.stream}.Consume(~{s.lv})
		//`~rows := livegen.NewStreamList(~statics, ~{batch}.Ops())
	} else {
		//`~rows := livegen.NewList(~statics)
	}
	//`for ~header {
	//`	~row := livegen.NewRow(~{rows})
	for j, slot := range s.slots {
		g.writeCodeBlocks(s.codes, j)
		slot.set(g, row, j)
	}
	g.writeCodeBlocks(s.codes, len(s.slots))
	//`	if err# := ~{row}.Add(~{s.key}); err# != nil {
	//`		return nil, err#
	//`	}
	//`}
	//`~{tree}.Set(~i, ~rows)
}

func (s rootSlot) set(g *liveGenerator, tree string, i int) {
	root := qudyGensym("root")
	statics := g.statics.ref(s.statics)
	//`~root := livegen.NewRoot(~statics)
	for j, slot := range s.slots {
		g.writeCodeBlocks(s.codes, j)
		slot.set(g, root, j)
	}
	g.writeCodeBlocks(s.codes, len(s.slots))
	//`~{tree}.Set(~i, ~root)
}

func (s condSlot) set(g *liveGenerator, tree string, i int) {
	if s.switched {
		s.setSwitch(g, tree, i)
		return
	}
	for k, b := range s.branches {
		cond := g.marked(b.excerpt)
		if k == 0 {
			//`if ~cond {
		} else {
			//`} else if ~cond {
		}
		b.set(g, tree, i)
	}
	//`} else {
	s.orElse.set(g, tree, i)
	//`}
}

func (s condSlot) setSwitch(g *liveGenerator, tree string, i int) {
	header := g.marked(s.header)
	//`switch ~header {
	for _, b := range s.branches {
		list := g.marked(b.excerpt)
		//`case ~list:
		b.set(g, tree, i)
	}
	//`default:
	s.orElse.set(g, tree, i)
	//`}
}

func (b condBranch) set(g *liveGenerator, tree string, i int) {
	branch := qudyGensym("branch")
	statics := g.statics.ref(b.statics)
	//`~branch := livegen.New(~statics)
	for j, slot := range b.slots {
		g.writeCodeBlocks(b.codes, j)
		slot.set(g, branch, j)
	}
	g.writeCodeBlocks(b.codes, len(b.slots))
	//`~{tree}.Set(~i, ~branch)
}
