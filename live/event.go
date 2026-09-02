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

// dispatch resolves name to an exported method on state that takes the
// Ctx and nothing else, and calls it with lv.
func dispatch(lv Ctx, state any, name string) error {
	m := reflect.ValueOf(state).MethodByName(name)
	if !m.IsValid() {
		return fmt.Errorf("live: no handler %q on %T", name, state)
	}
	if t := m.Type(); t.NumIn() != 1 || t.In(0) != reflect.TypeFor[Ctx]() {
		return fmt.Errorf("live: handler %s must take a live.Ctx and nothing else", name)
	}
	m.Call([]reflect.Value{reflect.ValueOf(lv)})
	return nil
}
