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
