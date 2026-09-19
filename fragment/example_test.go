// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package fragment_test

import (
	"fmt"
	"os"

	"github.com/bilus/live-templ/fragment"
)

// ExampleFragment_Render renders the withID fragment of the example file.
func ExampleFragment_Render() {
	src, _ := os.ReadFile("testdata/example.src")
	file, _ := fragment.Parse("example.src", src)
	withID, _ := file.Fragment("withID")
	text, _ := withID.Render(fragment.Args{"_ctx": "lv", "_id": `"Form"`})
	fmt.Println(text)
	// Output:
	// lv.WithID("Form")
}
