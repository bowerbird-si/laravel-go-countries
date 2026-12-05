// Package geojson holds the boundaries of the countries in github.com/bowerbird-si/laravel-go-countries
// as GeoJSON. Lookup returns one country's document by its ISO 3166-1 alpha-2 code, as PHP's
// Country::getGeoJson() does.
//
// Import it only where boundaries are drawn: it adds about 2.9 MB to the binary. The guide's page
// "Flags, boundaries and divisions" (docs/flags-geojson-divisions.md) has examples.
package geojson

import (
	"bytes"
	"embed"

	"github.com/bowerbird-si/laravel-go-countries/internal/bundle"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/countrycode"
)

//go:embed data
var embedded embed.FS

var files = bundle.New(embedded, "data")

// Lookup returns the boundaries of the country with the given ISO 3166-1 alpha-2 code as the
// upstream's GeoJSON document. PHP: Country::getGeoJson().
//
// The code is compared without regard to case. An unknown code gives an error that errors.Is
// reports as countries.ErrInvalidCountry. The document is returned as the upstream ships it, so a
// parser that insists on RFC 7946 rejects the properties-only entry of BQ, CW, SS, SX and XK.
func Lookup(code string) ([]byte, error) {
	i, err := countrycode.Index(code)
	if err != nil {
		return nil, err
	}
	data, err := files.Open(codetable.Countries[i] + ".json")
	if err != nil {
		panic("geojson: embedded data: " + err.Error())
	}
	return bytes.Clone(data), nil
}
