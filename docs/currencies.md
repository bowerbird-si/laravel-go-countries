# Currencies

This page covers the ISO 4217 currencies: those of one country, the list of every currency, and lookups by code.

## A country's currencies

```go
eg, _ := countries.Lookup("eg")

pound := eg.Currency()   // the first currency
pound.Code()             // "EGP"
pound.Name()             // "Egyptian Pound"
pound.Numeric()          // 818
pound.MinorUnit()        // 2: two decimal digits

eg.CurrencyIn("usd").Code()      // "EGP": not Egypt's, so the first currency
_, ok := eg.Currencies().Get("USD") // false: the exact lookup
```

| Go | PHP |
| --- | --- |
| `c.Currency()` | `$country->getCurrency()` |
| `c.CurrencyIn(code)` | `$country->getCurrency($code)` |
| `c.Currencies()` | `$country->getCurrencies()` |

`Currencies()` is a `Map[Currency]` keyed by code, in the data's order. `CurrencyIn` compares the code
without regard to case and falls back to the first currency, as PHP does; use `Currencies().Get(code)`
when a fallback would be wrong.

`Currency` is a small comparable value; `IsZero()` reports "no currency", which a country such as
Antarctica gives. `Numeric()` is an `int64`, the data's integer, the same on every architecture, and
so is `MinorUnit()`: format the numeric code with `%03d` for the standard's three digits. The data
holds a few numeric codes as zero-padded strings, `"036"` for the Australian dollar, and the JSON
keeps that spelling, as PHP's array does.

On a record from `Shortlist()` the currency has its code and nothing else.

## Every currency

```go
codes := countries.CurrencyCodes() // ["AED", "AFN", …], sorted: PHP's currencies()
all := countries.Currencies()      // 156 Currency values, sorted by code: PHP's currencies(true)
```

`Currencies()` gathers the currencies of every country in `All()`. When two countries describe the same
currency differently, the last one in code order decides, as in PHP.

## Look up a currency by code

```go
eur, err := countries.LookupCurrency("eur")
if errors.Is(err, countries.ErrInvalidCurrency) {
	// not a currency of any country
}
eur.Name() // "Euro"
```

The code is compared without regard to case, with PHP's folding for currencies (`mb_strtoupper`), so
`"eur"`, `"Eur"` and `"EUR"` find the euro, and `"ßp"` folds to `"SSP"`, the South Sudanese pound.

## JSON

A `Currency` marshals to the record the data holds, with the upstream's field names in the order
the data has them. A record the application changed with `With` is written as it holds it, keys,
order and all:

```json
{"iso_4217_code":"EGP","iso_4217_numeric":818,"iso_4217_name":"Egyptian Pound","iso_4217_minor_unit":2}
```

Next: [Flags, boundaries and divisions](flags-geojson-divisions.md).
