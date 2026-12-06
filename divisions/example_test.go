package divisions_test

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-countries/divisions"
)

// The quick start of the divisions package: the README and the guide show it, and CI runs it.
func Example() {
	provinces, err := divisions.Lookup("BE")
	if err != nil {
		log.Fatal(err)
	}
	antwerp, _ := provinces.Get("VAN")
	lat, _ := antwerp.Latitude()
	fmt.Println(provinces.Len(), provinces.Codes()[0], provinces.Codes()[1])
	fmt.Println(antwerp.Name(), lat)
	// Output:
	// 11 BRU VAN
	// Antwerpen (nl) 51.2194475
}
