// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package gosrc

// EditCallArg puts edit's text in place of argument i of the call in expr.
func EditCallArg(expr string, i int, edit func(Call, string) string) string {
	call, fset, err := parseCallExpr(expr)
	if err != nil || i < 0 || i >= len(call.Args) {
		return expr // no call, or no argument i: nothing to edit
	}
	parts := callOf(expr, fset, call)
	from := fset.Position(call.Args[i].Pos()).Offset
	to := fset.Position(call.Args[i].End()).Offset
	return expr[:from] + edit(parts, parts.Args[i]) + expr[to:]
}
