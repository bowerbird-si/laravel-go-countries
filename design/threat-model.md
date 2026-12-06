# Threat model

Internal note for maintainers. The package is `security_sensitive = true` in `kit.toml`: it decodes
JSON and Go values that an application may take from outside, and its first audit found a decoder
whose cost grew with the square of the number of keys.

## What the package is

Five packages with one job: answer questions about countries from data that is embedded in the
module. There is no network access, no file system access at run time, no configuration and no
logging. The data is generated from the pinned upstream release by `internal/gen`, and the
conformance tests compare the digests of the embedded files with what PHP read.

## Trust boundaries

| Input | Where it enters | Who may influence it |
| --- | --- | --- |
| A code | `Lookup`, `Valid`, `LookupCurrency`, `flags.SVG`, `geojson.Lookup`, `divisions.Lookup`, `Set.Get`, and the lookups by language or currency code | Anyone who can send a string to the application |
| A path, an operator and a value | `Where`, `WherePath` | The application, and its users when it passes a request's JSON on as the value |
| A Go value | `New`, `With` | The application, often a decoded request |
| A JSON document | `json.Unmarshal` into a `Country` | A decoded request or a stored record |
| A field value | `countryrule.Country()`, `countryrule.Currency()` | Anyone who can submit the form |

The outputs are values computed from the embedded data or from the application's own values. Two
outputs are files passed through byte for byte: the SVG flag and the GeoJSON boundaries.

## Threats and controls

| Threat | Control | Evidence |
| --- | --- | --- |
| A large or deep JSON document costs unbounded time or memory | `attr` accepts 16 MiB, 64 levels and 1,048,576 values per call; a slice is counted before it is copied; a nested `json.RawMessage` shares the budget of the call | `TestParseLimitsAndErrors`, `TestFromGoHasOneBudget`, `FuzzParse` |
| A record with very many keys costs time in proportion to the square of their number | `attr.Object` keeps an index from 32 keys on | `TestLargeObjectsStayQuick`: 65,536 keys in well under 2 s |
| A `Where` path makes the package walk without bound | a path is at most 512 bytes and 32 segments; the wildcard read is bounded by the record's size | `TestWhereReadsJSONAsPHPDecodesIt`, `FuzzWhere` |
| A code is used as a file path, as PHP's loader does | codes are looked up in a table; a path-like string is an unknown code | `lookupFails` in the conformance suite, `FuzzLookup` |
| A caller changes the shared data for everyone | lists and maps returned by getters are copies; `With` returns a copy | `TestReturnedValuesAreCopies`, `TestWithCopies` |
| A data race under concurrent use | the caches are `sync.Once` and `atomic.Pointer`; the suite runs with `-race` | `TestConcurrentUse` |
| A panic on an input nobody wrote a test for | fuzz targets for every input above, with a committed seed corpus | `FuzzParse`, `FuzzUnmarshalJSON`, `FuzzWhere`, `FuzzLookup`, `FuzzRule` |
| A vulnerable dependency | the data packages import the standard library alone; `govulncheck` runs in CI | `deps_test.go`, `scripts/kit ci` |
| A supply-chain change to the data | the embedded files are generated from the pinned upstream commit and compared by SHA-256 | `TestConformanceResources` and the assets' copies of it |

## What the package does not do

- It does not authorize anyone. A valid country code says that the code exists, nothing about the
  user who sent it.
- It does not sanitize the SVG flag or the GeoJSON. They are the upstream's files. Serve a flag as
  `image/svg+xml` or in an `<img>` tag; inline it only under the application's own content security
  policy.
- It does not check that a record decoded with `json.Unmarshal` is a real country, only that it has
  the six mandatory attributes. Use `Lookup` when the country must be one of the shipped ones.
- The time zone and locale lists are a snapshot; they do not track the host's zoneinfo.

## Before a release

Run every fuzz target for a minute, run `scripts/kit ci`, and record the independent `review-port`
audit and the independent security review in the release pull request.
