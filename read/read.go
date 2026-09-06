// Code generated from BOOK.org by make tangle. DO NOT EDIT.

// Package read turns text into a value of one of a fixed set of types.
package read

import (
	"fmt"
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

// byName is the same set by each type's name, with a reader for each.
var byName = map[string]func(string) error{
	"string":  check[string],
	"int":     check[int],
	"int64":   check[int64],
	"float64": check[float64],
	"bool":    check[bool],
}

// check reads s as T and keeps only the verdict.
func check[T Readable](s string) error {
	_, err := FromString[T](s)
	return err
}

// Reads reports whether read reads the type named.
func Reads(name string) bool {
	_, ok := byName[name]
	return ok
}

// Check reads s as the type named and reports the reader's verdict.
func Check(name, s string) error {
	reader, ok := byName[name]
	if !ok {
		return fmt.Errorf("read: no reader for %s", name)
	}
	return reader(s)
}
