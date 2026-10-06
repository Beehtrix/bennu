// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package pkg

type Thermostat struct{ Temperature int }

func (t *Thermostat) Set(lv Ctx, degrees int) {}

func (t Thermostat) Read(lv Ctx) {}

type Ctx struct{}

type shade string

type palette []string

type tone shade

type List[T any] struct{}

func (l *List[T]) Add(v T) {}

func helper(a, b int) {}
