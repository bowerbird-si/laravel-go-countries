// Package countries is a Go port of rinvex/countries: country and currency data for 250 countries
// and territories: names, ISO codes, languages, dialling, flags, divisions and GeoJSON, with
// Laravel validation rules.
//
// Lookup returns one country by its ISO 3166-1 alpha-2 code, compared without regard to case. All
// and Shortlist return every country, from PHP's long and short lists, and Where filters them by a
// dotted path, an operator and a value, as PHP's CountryLoader::where() does. A Country is an
// immutable value; its getters return what PHP's return, with the geography under Geo, the
// telephone data under Dialling and the other codes under Extra. Currencies, CurrencyCodes and
// LookupCurrency cover the ISO 4217 currencies.
//
// The data files of rinvex/countries v9.1.0 are embedded, so there is nothing to configure and no
// file or network access. Flags, GeoJSON boundaries and administrative divisions are in the
// packages flags, geojson and divisions, so a program that doesn't import them doesn't carry them.
// The validation rules are in countryrule.
//
// The guide, with a table of every PHP call and its Go equivalent, is in the docs folder of the
// repository and on https://oss.bowerbird.si.
//
// Upstream: https://github.com/rinvex/countries
package countries
