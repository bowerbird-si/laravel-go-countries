# Getting started

This page installs the module, looks up a first country and explains where the data comes from.

## Install

```sh
go get github.com/bowerbird-si/laravel-go-countries@v0.1.0
```

The module needs Go 1.27. The root package and the three asset packages use the standard library only;
the validation rules in `countryrule` use Laravel for Go (`go.laravel.com`).

## Look up a country

```go
package countries_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries"
)

func Example() {
	eg, err := countries.Lookup("eg")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(eg.Name(), eg.Alpha2(), eg.Alpha3(), eg.NumericCode())
	fmt.Println(eg.Capital(), eg.Currency().Code(), strings.Join(eg.Dialling().CallingCodes(), ","))
	// Output:
	// Egypt EG EGY 818
	// Cairo EGP 20
}
```

`Lookup` takes an ISO 3166-1 alpha-2 code in any case: `"eg"`, `"EG"` and `"Eg"` find the same country.
An unknown code returns an error that `errors.Is` matches with `countries.ErrInvalidCountry`.

The getters are grouped as the data is. The names, codes, capital, currencies and languages are methods
of `Country`; the geography is under `Geo()`, the telephone data under `Dialling()`, and the other codes
and classifications under `Extra()`:

```go
eg, _ := countries.Lookup("eg")
fmt.Println(eg.Geo().Region(), eg.Geo().Subregion()) // Africa Northern Africa
fmt.Println(eg.Dialling().InternationalPrefix())      // 00
fmt.Println(eg.Extra().GeonameID())                    // 357994
```

## Flags, boundaries and divisions

These are separate packages, so a program that never shows a flag doesn't carry the flags:

```go
import (
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
)
```

[Flags, boundaries and divisions](flags-geojson-divisions.md) shows each one.

## Where the data comes from

The module embeds the data files of rinvex/countries v9.1.0, unchanged. They come from
[countries/countries](https://github.com/countries/countries) (country data, regions and divisions,
MIT) and [mledoze/countries](https://github.com/mledoze/countries) (GeoJSON boundaries and
translations, under the Open Database License 1.0 and the Database Contents License 1.0). The SVG
flags come with the upstream package, which is released under the MIT License;
mledoze/countries, which the upstream credits for them, says they are not licensed under the
ODbL. The time zone names come from the IANA Time Zone Database, and the ICU 72.1 locale data is
under Unicode-DFS-2016. See [NOTICE](../NOTICE) for the bundled data's licence notices.

Each file is compressed on its own and decompressed the first time it is read. There is no file system
access, no network access and no configuration. A new release of the data comes with a new release of the
module.

Next: [The country record](country-record.md).
