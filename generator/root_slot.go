// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

// rootSlot renders a row's one element as a root tree the client tracks.
type rootSlot struct {
	statics []string
	slots   []slot
	codes   []codeBlock
}

func newRootSlot(statics []string, slots []slot, codes []codeBlock) rootSlot {
	return rootSlot{statics: statics, slots: slots, codes: codes}
}

// source returns an empty excerpt: a root slot binds no value of its own.
func (s rootSlot) source() excerpt { return excerpt{} }
