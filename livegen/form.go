// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/bilus/bennu/internal/interpreter"
	"github.com/bilus/bennu/internal/target"
)

// For syncs the form at v, then returns its identity for the for attribute.
func For[T, S any](lv interpreter.Ctx, v *T, sync func(S) error) string {
	if err := syncForm(v, sync); err != nil {
		lv.Warn("livegen.For cannot sync the form", "err", err)
	}
	name, _, _ := strings.Cut(reflect.TypeFor[T]().Name(), "[") // drops a generic type's arguments
	base, err := target.NewBaseType(name)
	if err != nil {
		return lv.ID().String() // an unnamed type adds no name
	}
	return target.NewReceiver(lv.ID(), base).String()
}

// syncForm calls sync with v and returns its error.
func syncForm[T, S any](v *T, sync func(S) error) error {
	f, ok := any(v).(S)
	switch {
	case sync == nil:
		return errors.New("the sync is nil")
	case !ok:
		return fmt.Errorf("%T is not a %v", v, reflect.TypeFor[S]())
	}
	return sync(f)
}
