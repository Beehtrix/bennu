// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

// On returns the wire name of a handler method, for a phx-* attribute:
// phx-click={ live.On(c.Inc) }. The name is the method's own, so renaming
// the method renames the event.
func On(f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	full := runtime.FuncForPC(v.Pointer()).Name()
	return strings.TrimSuffix(full[strings.LastIndexByte(full, '.')+1:], "-fm")
}

// Handlers is a state type's event table: each wire name in the page's
// statics beside the method that answers it. livegen writes one per state
// type, from the template's live.On calls.
type Handlers map[string]func(lv Ctx)

// handlerTable is what a state type with an event table satisfies.
type handlerTable interface{ LiveHandlers() Handlers }

// dispatch looks name up in the state's event table and calls the handler
// with lv. A state without a table, or a name the table lacks, is an error.
func dispatch(lv Ctx, state any, name string) error {
	table, ok := state.(handlerTable)
	if !ok {
		return fmt.Errorf("live: %T has no event table: run livegen", state)
	}
	handler, ok := table.LiveHandlers()[name]
	if !ok {
		return fmt.Errorf("live: no handler %q on %T", name, state)
	}
	handler(lv)
	return nil
}
