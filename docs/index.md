# laravel-go-countries

Go port of [`rinvex/countries`](https://github.com/rinvex/countries): country and currency data for 250 countries and territories: names, ISO codes, languages, dialling, flags, divisions and GeoJSON, with Laravel validation rules.

It returns what rinvex/countries v9.1.0 returns, apart from twenty-three deliberate differences that
the README lists, and is tested against fixtures that PHP generated. The data is embedded in the
module, so there is nothing to publish, download or configure.

Read the pages in this order:

1. [Getting started](getting-started.md): install the module, look up a country, and see where the
   data comes from.
2. [The country record](country-record.md): `Country` as a value, the three sources of records, `Map`,
   `Tristate`, names, translations and languages, `Get` and `With`.
3. [Finding countries](finding-countries.md): `Lookup`, `All`, `Shortlist`, `Valid` and `Where` with its
   paths, wildcards and operators.
4. [Currencies](currencies.md): a country's currencies and the list of every currency.
5. [Flags, boundaries and divisions](flags-geojson-divisions.md): the three opt-in asset packages.
6. [Validation](validation.md): the `country` and `currency` rules in a Laravel for Go form.
7. [Time zones and locales](timezones-and-locales.md): what the lists hold and how to use them.
8. [Cookbook](cookbook.md): a country selector, a checkout form, the flags of a region and time zones
   for a schedule.
9. [Migrating from PHP](migrating-from-php.md): each PHP call and its Go equivalent, and the behaviour
   that differs.
10. [Troubleshooting](troubleshooting.md): symptom, cause and fix for the errors and the surprises.
11. [Security](security.md): what the package trusts, its limits, and what the application must do.

The API reference, with the PHP equivalent of every function, is on
[pkg.go.dev](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-countries) once the module is
released, and in `go doc` before that.

Community package, not affiliated with Laravel.
