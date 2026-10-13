// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package bennu

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/bilus/bennu/form"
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

// For returns a form field's identity for its for attribute, and syncs the form.
func For[T any](lv Ctx, v *T) string {
	if f, ok := any(v).(form.Struct); ok {
		if err := form.Sync(f); err != nil {
			lv.Warn("bennu.For cannot sync the form", "err", err)
		}
	}
	name, _, _ := strings.Cut(reflect.TypeFor[T]().Name(), "[") // drops a generic type's arguments
	base, err := target.NewBaseType(name)
	if err != nil {
		return lv.ID().String() // an unnamed type adds no name
	}
	return target.NewReceiver(lv.ID(), base).String()
}
