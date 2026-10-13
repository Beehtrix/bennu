// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package read turns text into a fixed set of basic types, and back.
package read

import (
	"fmt"
	"reflect"
	"strconv"
)

// Readable is the set of types that can be read from strings.
type Readable interface {
	string | int | int64 | float64 | bool
}

// FromString reads s as T.
func FromString[T Readable](s string) (T, error) {
	var v T
	var err error
	switch p := any(&v).(type) {
	case *string:
		*p = s
	case *int:
		*p, err = strconv.Atoi(s)
	case *int64:
		*p, err = strconv.ParseInt(s, 10, 64)
	case *float64:
		*p, err = strconv.ParseFloat(s, 64)
	case *bool:
		*p, err = strconv.ParseBool(s)
	}
	return v, err
}

// byKind is the same set by kind, with a reader for each.
var byKind = map[reflect.Kind]func(string) (any, error){
	reflect.String:  parse[string],
	reflect.Int:     parse[int],
	reflect.Int64:   parse[int64],
	reflect.Float64: parse[float64],
	reflect.Bool:    parse[bool],
}

// parse reads s as T and returns the value as any.
func parse[T Readable](s string) (any, error) {
	v, err := FromString[T](s)
	return v, err
}

// Reads reports whether read reads values of kind k.
func Reads(k reflect.Kind) bool {
	_, ok := byKind[k]
	return ok
}

// Check reads s as a value of kind k and reports the reader's verdict.
func Check(k reflect.Kind, s string) error {
	reader, ok := byKind[k]
	if !ok {
		return fmt.Errorf("read: no reader for %s", k)
	}
	_, err := reader(s)
	return err
}

// Set reads s into v, a settable value of a readable kind.
func Set(v reflect.Value, s string) error {
	if !v.IsValid() || !v.CanSet() {
		return fmt.Errorf("read: the value cannot be set")
	}
	reader, ok := byKind[v.Kind()]
	if !ok {
		return fmt.Errorf("read: no reader for %s", v.Kind())
	}
	x, err := reader(s)
	if err != nil {
		return err
	}
	v.Set(reflect.ValueOf(x).Convert(v.Type()))
	return nil
}

// Format returns the text of v, a value of a readable kind.
func Format(v reflect.Value) (string, error) {
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64), nil
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	}
	return "", fmt.Errorf("read: no formatter for %s", v.Kind())
}
