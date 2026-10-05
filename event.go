// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"fmt"
	"reflect"
	"runtime"

	"github.com/bilus/bennu/internal/target"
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
