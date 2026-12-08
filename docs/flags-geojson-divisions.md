# Flags, boundaries and divisions

This page covers the three asset packages, `flags`, `geojson` and `divisions`, which a program imports only where it needs them.

PHP reads these from the country object (`getFlag()`, `getGeoJson()`, `getDivisions()`). In Go they are
separate packages, so their data is linked into a binary only when the program imports them:

| Package | Adds about | PHP |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-countries/flags` | 1.2 MB | `$country->getFlag()` |
| `github.com/bowerbird-si/laravel-go-countries/geojson` | 2.9 MB | `$country->getGeoJson()` |
| `github.com/bowerbird-si/laravel-go-countries/divisions` | 0.25 MB | `$country->getDivisions()`, `getDivision($code)` |

Each takes an ISO 3166-1 alpha-2 code in any case, and an unknown code returns an error that `errors.Is`
matches with `countries.ErrInvalidCountry`. Pass a code you already have with `c.Alpha2()`.

## Flags

```go
package flags_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/flags"
)

func Example() {
	svg, err := flags.SVG("nl")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg"`), strings.HasSuffix(svg, "</svg>"))
	// Output:
	// true true
}
```

`SVG` returns the upstream's SVG document as a string, unchanged and not sanitized. Serve it as an
`image/svg+xml` file or in an `<img>` tag; inline it into HTML only under the application's own content
policy. For the flag as text, `Country.Emoji()` returns the emoji, such as "🇳🇱".

## Boundaries as GeoJSON

```go
package geojson_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-countries/geojson"
)

func Example() {
	nl, err := geojson.Lookup("NL")
	if err != nil {
		log.Fatal(err)
	}
	var collection struct {
		Type     string `json:"type"`
		Features []struct {
			Geometry struct {
				Type string `json:"type"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(nl, &collection); err != nil {
		log.Fatal(err)
	}
	fmt.Println(bytes.HasPrefix(nl, []byte(`{"type":"FeatureCollection"`)), len(collection.Features), collection.Features[0].Geometry.Type)
	// Output:
	// true 1 MultiPolygon
}
```

`Lookup` returns the document as `[]byte`, ready to write to a response or hand to a map library. It is
the upstream's file as shipped: for Bonaire (`BQ`), Curaçao (`CW`), South Sudan (`SS`), Sint Maarten
(`SX`) and Kosovo (`XK`) the feature has properties and no geometry, which a parser that enforces RFC 7946
rejects.

## Administrative divisions

```go
package divisions_test

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-countries/divisions"
)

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
```

`Lookup` returns a `Set` of the country's divisions (states, provinces, regions) by code, in the file's
order. Iterate it with `for code, division := range set.All()`. `Get(code)` matches the code exactly as
the data spells it, as PHP's `getDivision($code)` does, and reports a code the data lacks as not
found, where PHP returns `null`.

198 of the 250 countries have divisions in the data. For the other 52, `Lookup` returns an empty `Set`
and no error, where PHP returns `null`. An unknown country code gives `ErrInvalidCountry`, where PHP
returns `null` too. For Iceland and Panama the upstream file is a list, so their codes are `"0"`,
`"1"` and so on.

A `Division` has a `Name()`, `AltNames()`, the center from `Latitude()` and `Longitude()`, and a bounding
box from `Bounds()`. The coordinate getters also report whether the data has the value; a few divisions
have no center.

Next: [Validation](validation.md).
