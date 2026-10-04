// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package live

import (
	"fmt"
	"reflect"
	"runtime"

	"github.com/a-h/templ"
	"github.com/bilus/live-templ/target"
	"github.com/bilus/live-templ/internal/read"
	"github.com/bilus/live-templ/interpreter"
)

// On returns a handler method's event name, for a phx-* attribute.
func On(lv Ctx, f any) string {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("live: On wants a method, got %T", f))
	}
	m, err := target.NewMethodFromFunc(lv.ID(), runtime.FuncForPC(v.Pointer()).Name())
	if err != nil {
		panic(fmt.Sprintf("live: On: %v", err))
	}
	return m.String()
}

// For returns a form field's identity, for a form's for attribute.
func For[T any](lv Ctx, v T) string {
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	base, err := target.NewBaseType(t.Name())
	if err != nil {
		panic(fmt.Sprintf("live: For: %v", err))
	}
	return target.NewReceiver(lv.ID(), base).String()
}

// URL is a URL attribute's value the way templ writes it: a SafeURL as it
// is, any other string through templ's sanitizer.
func URL[T ~string](s T) string {
	u, err := templ.JoinURLErrs(s)
	if err != nil {
		panic(fmt.Sprintf("live: internal error: JoinURLErrs joins the errors it is given, none were given, and it returned %v", err))
	}
	return string(u)
}

// Event is a browser event, delivered to the handler it names. The
// interpreter declares it, for the same reason it declares Ctx.
type Event = interpreter.Event

// DispatchTable names the interpreter's table for the generated code.
type DispatchTable = interpreter.DispatchTable

// Param reads a handler parameter from the event, for the generated table.
func Param[T read.Readable](e Event, name string) (T, error) {
	return interpreter.Param[T](e, name)
}

// Arg is the compile-time witness of a phx-value expression type;
// livegen wraps the expression in Arg for the parameter's type, in the
// tree rendering function, so an expression of another type is a
// compile error.
func Arg[T read.Readable](v T) T { return v }
