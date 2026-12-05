// Package flags holds the SVG flags of the countries in github.com/bowerbird-si/laravel-go-countries.
// SVG returns one country's flag by its ISO 3166-1 alpha-2 code, as PHP's Country::getFlag() does.
//
// Import it only where flags are shown: it adds about 1.2 MB to the binary. The guide's page
// "Flags, boundaries and divisions" (docs/flags-geojson-divisions.md) has examples.
package flags

import (
	"embed"
	"sync/atomic"

	"github.com/bowerbird-si/laravel-go-countries/internal/bundle"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/countrycode"
)

//go:embed data
var embedded embed.FS

var (
	files = bundle.New(embedded, "data")
	cache [len(codetable.Countries)]atomic.Pointer[string]
)

// SVG returns the flag of the country with the given ISO 3166-1 alpha-2 code as the upstream's SVG
// document. PHP: Country::getFlag().
//
// The code is compared without regard to case. An unknown code gives an error that errors.Is
// reports as countries.ErrInvalidCountry. The document is returned as the upstream ships it, not
// sanitized: inline it into HTML only under the application's own content policy.
func SVG(code string) (string, error) {
	i, err := countrycode.Index(code)
	if err != nil {
		return "", err
	}
	if flag := cache[i].Load(); flag != nil {
		return *flag, nil
	}
	data, err := files.Open(codetable.Countries[i] + ".svg")
	if err != nil {
		panic("flags: embedded data: " + err.Error())
	}
	flag := string(data)
	cache[i].Store(&flag)
	return flag, nil
}
