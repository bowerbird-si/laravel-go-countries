# Finding countries

This page covers the lookups, the lists of every country, and `Where`, the port of PHP's `CountryLoader::where()`.

## One country: Lookup

```go
nl, err := countries.Lookup("NL")
if errors.Is(err, countries.ErrInvalidCountry) {
	// not an ISO 3166-1 alpha-2 code in the data
}
```

The code is compared without regard to case, with PHP's own folding (`mb_strtolower`): `"NL"`, `"nl"`
and `"Nl"` find the same country. Only codes are accepted: `"nld"`, `"Netherlands"` and path-like input
such as `"../nl"` are unknown codes.

`Valid(code)` answers the same question without returning the country. It is the check the `country`
validation rule makes:

```go
countries.Valid("Nl")    // true
countries.Valid("nld")   // false
countries.Valid("../nl") // false
```

## Every country: All and Shortlist

`All()` returns the 250 countries with their full data, in code order (`AD` to `ZW`), from the long list.
`Shortlist()` returns the short list's records, which hold only the names, the ISO codes, one calling
code, one currency code and the emoji. [The country record](country-record.md#three-sources-of-records)
explains how the three sources differ.

Both return a fresh slice, so filter and sort it with the standard library:

```go
eu := slices.DeleteFunc(countries.All(), func(c countries.Country) bool {
	return !c.Extra().EUMember().True()
})
slices.SortFunc(eu, func(a, b countries.Country) int { return strings.Compare(a.Name(), b.Name()) })
// 27 countries, from Austria to Sweden
```

## Where

`Where(path, operator, value)` returns the countries of `All()` whose attribute at `path` compares to
`value` under `operator`. It is PHP's `CountryLoader::where($key, $operator, $value)`, with the same
paths, operators and conversions.

```go
african, _ := countries.Where("geo.continent", "=", map[string]any{"AF": "Africa"}) // 58 countries
members, _ := countries.Where("extra.eu_member", "==", true)                         // 27
shared, _ := countries.Where("dialling.calling_code", "=", []string{"1"})            // CA, US
egypt, _ := countries.Where("currency.*.iso_4217_code", "=", []string{"EGP"})        // Egypt
large, _ := countries.Where("geo.area", ">", "12345678")                             // AQ, RU
```

PHP's two-argument form, `where('capital', 'Cairo')`, is `Where("capital", "=", "Cairo")`.

### Paths

- Segments are separated by dots, and list indexes are segments too: `"geo.area"`,
  `"dialling.calling_code.0"`.
- A `*` segment takes every element of a list or map and reads the rest of the path from each, giving a
  list: `"currency.*.iso_4217_code"` is `["EGP"]` for Egypt. When another `*` follows, the lists are
  flattened, as PHP's `collapse()` does.
- A country without the attribute is compared against `null`. So `Where("geo.landlocked", "=", nil)`
  matches the countries whose landlocked flag is missing, and also those where it is `false`, because
  `null == false` in PHP.
- `WherePath(segments, operator, value)` takes the path already split, for a key that contains a dot.
  With `nil` segments it compares the whole record. The segments are strings: PHP's key array can
  hold other values, such as a `null` that ends the walk there. An earlier wildcard collapses the
  results only if another `*` follows, as in `['currency', '*', null, '*']` but not
  `['currency', '*', null]`.

### Operators

| Operator | Meaning |
| --- | --- |
| `=` `==` | PHP's loose equality: `818 == "818"` is true |
| `!=` `<>` | its negation |
| `===` | equal and of the same type |
| `!==` | its negation |
| `<` `>` `<=` `>=` | PHP's ordering, with its conversions between strings and numbers |

The value is any JSON-compatible Go value: `nil`, a `bool`, a number, a `string`, a slice, a
`map[string]any`, a `json.RawMessage` or a `json.Number`. A map is compared with its keys in sorted
order, a `json.RawMessage` in the order of its object, and a `json.Number` as a decoder reads a
number: `json.Number("1002450")` is the integer, equal to Egypt's area under `===`. Key order
matters to `===` and to `<` and `>` on whole arrays, because PHP's arrays keep their order.

### Errors

```go
_, err := countries.Where("capital", "LIKE", "Cairo")
// countries: unknown where operator: "LIKE"
```

- An operator PHP doesn't know gives `ErrInvalidOperator`. PHP compares with `=` instead, which hides
  typos.
- A path longer than the limit gives `ErrInvalidPath`: more than 512 bytes with its dots, or more
  than 32 segments, for `Where` and `WherePath` alike.
- A value that isn't JSON data, such as a channel or a function, gives `ErrInvalidValue`, and so does a JSON number beyond the range of a double, such as `1e309`. PHP's `json_decode` reads that number as `INF`.
- A `json.Number` follows JSON's grammar, not Go's parsers: `+1`, `01`, `1_000`, `NaN` and `Inf` give `ErrInvalidValue`. A decoder that uses `UseNumber` never produces them; this is for values an application builds itself.

Next: [Currencies](currencies.md).
