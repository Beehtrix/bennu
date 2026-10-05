// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// styleSlot holds the dynamic in front of an element for its CSS components' styles.
type styleSlot struct{ excerpt }

func newStyleSlot(classes excerpt) styleSlot { return styleSlot{classes} }

// set writes nothing: the element's class slot sets this dynamic.
func (s styleSlot) set(*liveGenerator, string, int) {}
