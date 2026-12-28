# laravel-go-countries

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-countries/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-countries/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-countries) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-countries/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%209%2C386%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND ODbL-1.0 AND Unicode-DFS-2016](https://img.shields.io/badge/licence-MIT%20AND%20ODbL--1.0%20AND%20Unicode--DFS--2016-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`rinvex/countries`](https://github.com/rinvex/countries): country and currency data for 250 countries and territories: names, ISO codes, languages, dialling, flags, divisions and GeoJSON, with Laravel validation rules.

It returns what the PHP package returns, for every country and every getter, except for twenty-three
deliberate differences, and is tested against 9,386 fixtures that PHP itself generated. The data is
embedded in the module: no files to publish, no network, no configuration.

**Status:** alpha.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-countries@v0.4.0
```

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

This is the `Example` function of [`example_test.go`](example_test.go), which CI runs. The
[guide](docs/index.md) covers lookups and `Where`, currencies, flags, boundaries, divisions and the
validation rules.

## PHP parity

<!-- kit:parity -->
Follows [rinvex/countries](https://github.com/rinvex/countries) v9.1.0 (commit `7ece45802399`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 104 | 81 | 23 | 0 | 9,386 | 2026-12-08 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-countries/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Twenty-three abilities differ on purpose. [`parity.toml`](parity.toml) gives each one's reason and tests.

Codes and queries:

- **A code is only a code.** PHP builds a file path from the code, so `country('../translations/eg')`
  reads another file and `country('longlist')` reads the long list as one record. `Lookup` accepts
  two-letter country codes only; anything else is `ErrInvalidCountry`. No lookup builds a file
  name from the code it is given.
- **An unknown `where` operator is an error.** `Where("capital", "LIKE", "Cairo")` gives
  `ErrInvalidOperator`, where PHP silently compares with `=`. A path longer than 512 bytes or 32
  segments, dots included, gives `ErrInvalidPath`; PHP has no limit. `WherePath` takes string
  segments only: PHP's key array can hold other values, such as a `null` that ends the walk of the
  path there. An earlier wildcard collapses the results only if another `*` follows, as in
  `['currency', '*', null, '*']` but not `['currency', '*', null]`. A JSON number beyond
  the range of a double, such as `1e309`, is `ErrInvalidValue`; PHP's `json_decode` reads it as
  `INF`.
- **An unknown code is an error for the assets too.** `flags.SVG`, `geojson.Lookup` and
  `divisions.Lookup` report `ErrInvalidCountry`; PHP's `getFlag()`, `getGeoJson()` and
  `getDivisions()` return null.
- **Divisions are typed.** A country without divisions gives an empty `divisions.Set`, and `Set.Get`
  reports a code the data lacks as not found; PHP's `getDivisions()` and `getDivision()` return null.

Where PHP throws a `TypeError` or `ValueError`:

- **Short-list records answer.** On a record from `Shortlist()`, `CallingCode()` returns the calling
  code, `Currency()` the currency by its code and `Currencies()` a list of that one currency. PHP
  throws.
- **A record that can't be built is `ErrMissingAttributes`.** `New` reports it for a mistyped
  mandatory attribute and for a code that is not a string, where PHP throws, or passes the value
  through and throws from a later getter.
- **Areas are a `float64`.** `Area()` returns the area of Monaco, the US Minor Outlying Islands and
  the Vatican, which PHP's `?int` getter throws on, and returns any area as a `float64`: an integer
  beyond 2^53 can lose precision there, where PHP returns every integer exactly. `Get("geo.area")`
  returns the data's exact value.
- **Codes the data holds as the integer 0** (EDGAR, ITU, FIFA, MARC and the international prefix of a
  few countries) are an empty string, as is any number where a string getter throws in PHP.
- **Kosovo's missing dialling lengths** are 0 and an empty list.
- **The Maldives' own record holds `false` for its data-protection regime.** `DataProtection()` returns
  an empty string; PHP's untyped getter returns the boolean.
- **A country code of another byte length than two** gives no time zones, where PHP throws a
  `ValueError`. The exceptions are `""` and `"0"`, for which the port returns `nil` and PHP returns
  `null`. Both return an empty list for an unknown two-byte code.

Values that don't change:

- **No setter.** A `Country` never changes. `New` builds one from a whole record and keeps the
  constructor's check; `With(key, value)` returns a copy with one attribute set, and reports
  `ErrMissingAttributes` for a value that empties a mandatory attribute, where PHP's `set()` stores
  anything. Each `With` copies the top-level record. Use `New` with all the attributes when
  building a record with many keys.
- **Typed getters.** After `With` gives an attribute another shape, a getter returns its zero value
  for it: `TLDs()` gives `nil` for a map, where PHP returns the map intact. It leaves out
  any element that is not a string.
  `UsesPostalCode()`, `Landlocked()` and `EUMember()` give `Unknown` for a value that is not a bool,
  `AR5()` and `DataProtection()` give an empty string for a value that is not a text. PHP's
  `?string` and `?array` getters throw a `TypeError` when their declared types reject the value.
  Its untyped getters return the value as it is. The map getters keep a list keyed by its index
  and read each element as their type: `Languages()` gives an empty string for a language that is not a text, and `Currencies()`
  a currency with the key as its code for one that is not a record. `TranslationIn()` returns a
  native name the application set as something that is not a record as it holds it, with empty
  names, where PHP's `getTranslation()` throws a `TypeError`. The shipped data always has the
  expected shapes.
- **Time zones and locales are a snapshot.** `Timezones()` and `Locales()` return the lists of the pinned
  test environment (tzdata 2026.5, ICU 72.1), the same on every server. PHP reads the server's own.

A limit of PHP's own sort:

- **Keys that compare in no consistent order.** `Translations()` orders its keys with the comparison
  PHP's `ksort()` uses, which gives one order for most keys. Native names set with keys such as
  `" 10"`, `"!"` and `10`, which the merge renumbers to `0`, leave that comparison circular: PHP's
  order then comes from its own sort algorithm. The port holds the same names and answers each one
  the same, but another one may come first for `Translation()`.

Laravel:

- **The rules' lifecycle.** Each rule answers as PHP's rule does for every value. Through Laravel for
  Go's validator, an optional field skips the rule for null, a form feed and Unicode spaces such as
  U+00A0, and runs it for a NUL. Laravel skips exactly the values `trim` empties, and runs the rule
  for null. So an optional field passes and fails on different values. With `rule.Required`, every
  one of these values fails the form in both.
- **English messages.** The rules ship "The :attribute field must be a valid country code." and the
  currency equivalent. PHP passes translation keys it ships no translation for. `Message` replaces them.
- **No service provider.** Laravel for Go has no named rules: `countryrule.Country()` and
  `countryrule.Currency()` are values placed on the field.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-countries@v0.4.0
```

| Import | What it adds |
| --- | --- |
| `github.com/bowerbird-si/laravel-go-countries` | Countries, currencies, `Where`, time zones and locales |
| `github.com/bowerbird-si/laravel-go-countries/flags` | SVG flags (about 1.2 MB) |
| `github.com/bowerbird-si/laravel-go-countries/geojson` | GeoJSON boundaries (about 2.9 MB) |
| `github.com/bowerbird-si/laravel-go-countries/divisions` | States, provinces and regions (about 0.25 MB) |
| `github.com/bowerbird-si/laravel-go-countries/countryrule` | The `country` and `currency` validation rules |

Every data file is embedded, compressed one file at a time, and a lookup decompresses only the country
it needs. The asset packages are separate so a program that never shows a flag doesn't carry them.
There is nothing to configure. Only `countryrule` imports the framework; the other packages need the
standard library alone.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-countries` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
126 tests · 9,386 PHP fixtures · 8 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-countries`](https://github.com/bowerbird-si/laravel-rust-countries): the Rust version of this package.
- [`laravel-go-phone`](https://github.com/bowerbird-si/laravel-go-phone) ([docs](https://oss.bowerbird.si/go-phone/)): parse, validate and format phone numbers using ISO country codes.
- [`laravel-go-iban`](https://github.com/bowerbird-si/laravel-go-iban) ([docs](https://oss.bowerbird.si/go-iban/)): validate IBAN bank accounts using the same ISO country codes.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

A port of [rinvex/countries](https://github.com/rinvex/countries), whose data files this module embeds
unchanged. Those files come from:

- [countries/countries](https://github.com/countries/countries): country data, regions and divisions.
- [mledoze/countries](https://github.com/mledoze/countries): GeoJSON boundaries, translations and
  the SVG flags.
- The [IANA Time Zone Database](https://www.iana.org/time-zones) for the time zone names, and
  [ICU](https://icu.unicode.org) for the locales of each region.

[`NOTICE`](NOTICE) has the licence notices and the further sources the upstream names.

## Status and licence

<!-- kit:licence -->
Licence: `MIT AND ODbL-1.0 AND Unicode-DFS-2016`. The [MIT licence](LICENSE) covers the code. See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for bundled data.
<!-- /kit:licence -->

Maintenance status: active. The embedded data files keep the terms of their sources. The country
data, regions and divisions come under MIT. The translations and the boundaries are
mledoze/countries data: its database is under the Open Database License 1.0 and its contents under
the Database Contents License 1.0, and both texts ship in the repository. The SVG flags come with
the upstream package, which is released under the MIT License; mledoze/countries, which the upstream
credits for them, says they are not licensed under the ODbL. An emblem has its own copyright
status, so check a flag's before you reuse it. The time zone and locale tables follow the terms
named in [`NOTICE`](NOTICE).

Community package, not affiliated with Laravel.
