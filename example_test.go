package countries_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-countries"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(countries.Version != "")
	// Output: true
}
