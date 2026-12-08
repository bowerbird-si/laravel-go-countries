# The country record

This page describes `Country` and the types its getters return: `Map`, `Tristate`, `Translation` and the grouped data.

## A country is a value

`countries.Country` holds one country's data. It never changes: there is no setter, and `With` returns a
copy. Pass it by value and share it between goroutines freely.

`Country` values are not comparable with `==`. Compare countries by code: `a.Alpha2() == b.Alpha2()`.
The zero value is "no country": `IsZero()` reports true and every getter returns its zero value.

Getters return a zero value when the data has none: `""` for a string, `0` for a number, `nil` for a
slice, and a zero `Currency`, `VATRates` or `Translation`. When the difference between "absent" and
"empty" matters, use `Get` (below).

## Three sources of records

As in PHP, a record comes from one of three files, and they don't hold the same fields:

| Call | PHP | Source | Fields |
| --- | --- | --- | --- |
| `Lookup(code)` | `country($code)` | the country's own file | everything |
| `All()` | `countries(true)` | the long list | everything |
| `Shortlist()` | `countries()` | the short list | names, ISO codes, one calling code, one currency code, the emoji |

For five countries the long list differs from the country's own file: Antarctica (`aq`), Lebanon (`lb`),
the Maldives (`mv`), the Netherlands (`nl`) and Singapore (`sg`). The Netherlands' own file has a reduced
VAT rate of 9, the long list 6; Lebanon's IOC code is `LBN` in its file and `LIB` in the long list. The
port keeps each source as PHP reads it, so `Lookup("nl")` and the Netherlands in `All()` give different
answers, exactly as they do in PHP.

On a short-list record, the getters for fields the short list lacks return zero values. `CallingCode()`,
`Currency()` and `Currencies()` return the one value the short list has, where PHP throws a `TypeError`.

## Names

```go
ch, _ := countries.Lookup("ch")
ch.Name()                    // "Switzerland"
ch.OfficialName()            // "Swiss Confederation"
ch.NativeName()              // "Suisse": the first native language's name
ch.NativeNameIn("gsw")       // "Schweiz"
ch.NativeNameIn("zzz")       // "Suisse": not a native language, so the first one
ch.NativeOfficialNameIn("ita")
ch.Demonym()
ch.AltSpellings()
```

`NativeNameIn`, `NativeOfficialNameIn`, `LanguageIn` and `CurrencyIn` compare the code without regard to
case and fall back to the first entry when it doesn't match, as PHP's optional-argument getters do. For an
exact lookup, use the map: `ch.NativeNames().Get("gsw")`.

`Translations()` holds the country's common and official name in every language the data has, by language
code, ordered as PHP's `ksort()` orders the keys: numbers by value, then the rest as text.
`TranslationIn("jpn")` returns one language, compared case-sensitively as PHP compares it, and falls back to
the first language in that order:

```go
ch.TranslationIn("jpn").Common() // "スイス"
ch.Translation().Common()        // "Schweiz": "deu" sorts first for Switzerland
```

Native names set with `With` join the map, as they do in PHP. When their keys compare in no consistent
order, such as `" 10"`, `"!"` and `10`, the port keeps its own order where PHP's comes from its sort; every
name is still found by its key. A native name set to something that is not a record, such as a string,
is returned by `TranslationIn()` as it holds it, with empty names: PHP's `getTranslation()` throws a
`TypeError` there, while its `getTranslations()` returns the value as it is.

## Languages

`Languages()` maps ISO 639-3 codes to the English names of the official languages, in the data's order.
`Language()` is the first; `LanguageIn("fra")` picks one.

```go
us, _ := countries.Lookup("us")
name, ok := us.Languages().Get("eng") // "English", true
```

## Map: PHP's associative arrays

`Map[V]` is what PHP returns as an associative array: ordered, read-only, keyed by string.

```go
langs := ch.NativeNames()
langs.Len()                // 4
langs.Keys()               // [fra gsw ita roh]
key, name, ok := langs.First()
for code, name := range langs.All() {
	fmt.Println(code, name.Common())
}
```

`Get` matches the key exactly as written. The zero `Map` stands for PHP's `null` and marshals to `null`;
an empty map from the data marshals as the data has it, `{}` or `[]`.

## Tristate: booleans the data may leave out

`postal_code`, `landlocked` and `eu_member` are `true`, `false` or missing, and PHP's
`usesPostalCode()`, `isLandlocked()` and `isEuMember()` return just that: `true`, `false` or `null`. Their
getters return a `Tristate`: `countries.True`, `countries.False` or `countries.Unknown`. It doesn't
convert to `bool`, so the missing case can't go unnoticed.

```go
no, _ := countries.Lookup("no")
member := no.Extra().EUMember()
member.Known() // false: the data says nothing about Norway
member.True()  // false
```

`True()` answers the yes-or-no question, as `if ($country->isEuMember())` does in PHP, where `null`
counts as false. `Known()` tells "not recorded" from `false`, which that `if` cannot.

## Grouped data

| Getter | Holds | PHP |
| --- | --- | --- |
| `Geo()` | continent, region and subregion with their codes, coordinates, area, borders, `Landlocked`, `UsesPostalCode`, `Independence` | `getGeodata()` and its getters |
| `Dialling()` | calling codes, national and international prefixes, number lengths | the dialling getters |
| `Extra()` | codes of other organisations (FIFA, IOC, ITU, EDGAR, …), the address format, `EUMember`, `DataProtection`, `VATRates` | `getExtra()` and its getters |

Each group is a value with zero-value getters, like `Country`.

## Get and With

`Get(key)` reads any attribute by its dotted path, in plain Go values (`map[string]any`, `[]any`,
`string`, `int64` or `float64`, `bool`), as PHP's `get($key)` does. It reports whether the key exists:

```go
area, ok := eg.Get("geo.area") // 1002450, true
_, ok = eg.Get("nope")         // nil, false
```

A key that is missing or set to `null` gives `(nil, false)`; a `null` found inside a path gives
`(nil, true)`. `Attributes()` returns the whole record.

`With(key, value)` returns a copy with one attribute set, as PHP's `set($key, $value)`, which changes the
object in place. The key is taken literally: `"geo"` replaces all of the geography, while `"geo.area"`
adds an attribute named `geo.area` that `Get("geo.area")` and the getters, such as `Geo().Area()`, find
before the area inside `geo`. `Area()` returns a `float64`, so it can return a fraction where PHP's
getter throws. Integers beyond 2^53 can lose precision in the conversion.
Use `Get("geo.area")` for the data's exact value.

```go
moved, err := eg.With("capital", "Alexandria")
eg.Capital()    // "Cairo"
moved.Capital() // "Alexandria"
```

Each call to `With` copies the top-level record. Successive calls that add many keys take quadratic
work. Pass all the attributes to `New` to build the record in one pass.

The copy must still hold the six attributes every country needs (the common, official, native and
native official names, and the alpha-2 and alpha-3 codes), or `With` returns `ErrMissingAttributes`. A
value that isn't JSON data gives `ErrInvalidValue`. A `json.Number` is read as a decoder reads a
number, so it has to follow JSON's grammar: `json.Number("1_000")` gives `ErrInvalidValue`, where
`strconv.ParseFloat` reads the literal as 1000.

The typed getters expect the data's shapes. If `With` stores a map where a getter expects a list, the
getter returns nothing for it. The map getters keep a list keyed by its index and read each element
as their type: `Languages()` gives an empty string for a language that is not a text.

## Building and serialising records

`New(attrs)` builds a `Country` from a `map[string]any` in the upstream JSON's shapes, with the same check
as `With`. A `Country` marshals to JSON with the upstream's key order, and unmarshals from it:

```go
data, _ := json.Marshal(eg)

var back countries.Country
err := json.Unmarshal(data, &back)
```

Next: [Finding countries](finding-countries.md).
