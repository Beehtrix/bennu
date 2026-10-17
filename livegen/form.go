// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package livegen

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/bilus/bennu/internal/livectx"
)

// For syncs the form at v, then returns lv's id for the for attribute.
func For[T, S any](lv livectx.Ctx, v *T, sync func(S) error) string {
	if err := syncForm(v, sync); err != nil {
		lv.Warn("livegen.For cannot sync the form", "err", err)
	}
	return lv.ID().String()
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
