// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/tree"
)

// Scripts renders the script elements of script components, through templ.
// It takes lv as a Ctx, as CSS does.
func Scripts(lv interpreter.Ctx, scripts ...templ.ComponentScript) tree.Markup {
	var b strings.Builder
	if err := templ.RenderScriptItems(lv, &b, scripts...); err != nil {
		panic(fmt.Sprintf("live: internal error: RenderScriptItems fails only on a write, a strings.Builder fails no write, and it returned %v", err))
	}
	return tree.Raw(b.String())
}
