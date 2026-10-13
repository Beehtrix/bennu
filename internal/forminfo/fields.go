// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package forminfo

import "fmt"

// Fields is a form struct's tagged fields in declaration order.
type Fields []Field

// Check returns an error for the first broken rule among the fields.
func (fs Fields) Check(structName string) error {
	readsSlice := map[string]bool{} // each list input, true when a slice reads it
	for _, f := range fs {
		if f.InputName == "" {
			continue
		}
		if broken := f.broken(); broken != "" {
			return fmt.Errorf("%s.%s %s", structName, f.Name, broken)
		}
		if !f.IsList() {
			continue
		}
		slice := f.Value == ""
		if was, ok := readsSlice[f.InputName]; ok && was != slice {
			return fmt.Errorf("%s reads %q both into a slice and into bools with value: tags", structName, f.InputName)
		}
		readsSlice[f.InputName] = slice
	}
	return nil
}

// ByName returns the field with the Go name.
func (fs Fields) ByName(name string) (Field, bool) {
	for _, f := range fs {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// ByInputName returns the fields with the input name, in declaration order.
func (fs Fields) ByInputName(name string) Fields {
	var found Fields
	for _, f := range fs {
		if f.InputName == name {
			found = append(found, f)
		}
	}
	return found
}
