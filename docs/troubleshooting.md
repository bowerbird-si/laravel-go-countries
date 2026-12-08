# Troubleshooting

Symptom, cause and fix for the failures that come up with this package: the errors it returns, records that look incomplete, and lists that differ between servers.

## `ErrInvalidCountry` for a code that should exist

**Symptom.** `countries.Lookup("nld")`, `Lookup("Netherlands")` or `Lookup("../nl")` returns an error that `errors.Is` matches with `countries.ErrInvalidCountry`.

**Cause.** `Lookup` takes an ISO 3166-1 alpha-2 code: two letters. `nld` is the alpha-3 code, and the other two are not codes. PHP's `country()` builds a file path from what it is given and reads other files with such input; the port takes codes only.

**Fix.** Use `NL`. For a name, search `countries.All()` by `Name()` or in `Translations()`.

## `Lookup("uk")` fails

**Cause.** `UK` is not an ISO 3166-1 code. The United Kingdom is `GB`.

## `ErrMissingAttributes` from `New` or `With`

**Cause.** A record needs six attributes that are not empty: the common, official, native and native official names, and the alpha-2 and alpha-3 codes. `New` and `With` also refuse a code that is not a string, where PHP passes it through and throws from a later getter.

**Fix.** Build from a complete record, as `All()` and `Lookup` return them, and keep the six attributes when you change others with `With`.

## `Where` returns `ErrInvalidOperator`

**Cause.** PHP's two-argument `where('capital', 'Cairo')` has no operator, and PHP compares with `=` for an operator it does not know. The port takes the operator explicitly and reports one it does not know.

**Fix.** Write `Where("capital", "=", "Cairo")`. The operators are `=`, `==`, `!=`, `<>`, `<`, `>`, `<=`, `>=`, `===` and `!==`.

## `Where` returns `ErrInvalidPath`

**Cause.** The path is longer than 512 bytes with its dots, or has more than 32 segments. PHP has no limit, so a long path simply matched nothing there.

**Fix.** Build the path from a fixed set of segments rather than from a request. `ErrInvalidValue` means the value was not JSON data or was past the limits in [Security](security.md#limits).

## `Where` finds nothing for a list in another order

**Symptom.** `Where("geo.borders", "===", []string{"FRA", "DEU", "LUX", "NLD"})` finds Belgium, and
the same four codes in another order find nothing, with `==` as with `===`.

**Cause.** PHP compares arrays key by key, and a list's keys are its positions. `===` also keeps the
types apart: a whole number is an `int64` and `1.0` a `float64`, and those are not identical.

**Fix.** Pass the list in the data's order. A Go map is compared with its keys sorted, so pass a
`json.RawMessage` when a value has to keep the order the data has.

## A record from `Shortlist()` has no capital

**Cause.** The short list holds the names, the ISO codes, one calling code, one currency code and the emoji, as it does in PHP.

**Fix.** Use `All()` or `Lookup` for the other fields.

## Two answers for one country

**Symptom.** The Netherlands' reduced VAT rate is `[6]` in `All()` and `[9]` from `Lookup("nl")`.

**Cause.** There are three sources: the country's own file, the long list and the short list. Five countries differ between their own file and the long list: `aq`, `lb`, `mv`, `nl` and `sg`.

**Fix.** Read the source the PHP application read.

## `time.LoadLocation` fails for a name `Timezones()` returned

**Cause.** The host has no zoneinfo for the name, or none at all, as in a scratch container.

**Fix.** Add `import _ "time/tzdata"` or install the `tzdata` package, and still handle the error.

## The time zone or locale list differs from a PHP server's

**Cause.** PHP reads the server's own tzdata and ICU. The port returns the lists of the environment its fixtures were generated in, so every server gets the same answer.

**Fix.** Take a new release of the module when the fixtures are regenerated.

## The `country` rule passes an empty field

**Cause.** The rule is not a presence rule: like every such rule in Laravel for Go, it skips a value that is missing, null or blank.

**Fix.** Add `rule.Required` before it.

## The `country` rule fails a code that should pass

**Cause.** The value is not a two-character code: `"USA"`, `"UK"` or `"US "` with its trailing space all fail. The rule counts characters, so the emoji flag of a country fails too.

**Fix.** Trim the input in the form and send the alpha-2 code.

## An optional field passes here and fails in a PHP application

**Symptom.** A field with the `country` rule alone passes for null, for a form feed or for a Unicode space such as U+00A0, and fails for a NUL. A PHP application answers the other way round.

**Cause.** Laravel for Go treats every Unicode white space as blank and skips the rule; Laravel skips what `trim` empties and runs the rule for null.

**Fix.** Add `rule.Required`: then every one of these values fails the form in both. [Validation](validation.md#what-counts-as-blank) has the details.

## `flags.SVG`, `geojson.Lookup` or `divisions.Lookup` returns `ErrInvalidCountry`

**Cause.** The code is not a country in the data. Every country has a flag and boundaries. PHP returns null here, which hides a wrong code.

**Fix.** Look up the country first, and pass `c.Alpha2()`.

## The binary grew after an import

**Cause.** The asset packages embed their files: `flags` about 1.2 MB, `geojson` about 2.9 MB and `divisions` about 0.25 MB, compressed.

**Fix.** Import each only in the program that shows it.

## A currency's numeric code is `"036"` in JSON

**Cause.** The data spells three numeric codes as zero-padded strings: `"036"` for the Australian dollar, `"064"` for the ngultrum and `"068"` for the boliviano. The JSON keeps the data's spelling, as PHP's array does.

**Fix.** `Numeric()` returns the integer: format it with `%03d` for the standard's three digits.

Next: [Security](security.md).
