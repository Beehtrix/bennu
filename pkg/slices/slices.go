// Package slices holds helpers for slices that the standard library lacks.
package slices

// Map returns the results of f for each element, in order. A nil slice
// gives nil.
func Map[S ~[]E, E, R any](s S, f func(E) R) []R {
	if s == nil {
		return nil
	}
	out := make([]R, len(s))
	for i, e := range s {
		out[i] = f(e)
	}
	return out
}
