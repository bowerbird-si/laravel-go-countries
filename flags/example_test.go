package flags_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/flags"
)

// The quick start of the flags package: the README and the guide show it, and CI runs it.
func Example() {
	svg, err := flags.SVG("nl")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg"`), strings.HasSuffix(svg, "</svg>"))
	// Output:
	// true true
}

func Example_unknownCode() {
	_, err := flags.SVG("nld")
	fmt.Println(err)
	// Output:
	// countries: unknown country code: "nld"
}
