# Threat model

Internal note for maintainers. The package is `security_sensitive = true` in `kit.toml`: it decodes
JSON and Go values that an application may take from outside, and its first audit found a decoder
and map builders whose cost grew with the square of the number of keys.

## What the package is

Five packages with one job: answer questions about countries from data that is embedded in the
module. There is no network access, no file system access at run time, no configuration and no
logging. `internal/gen` writes the data files from the pinned upstream release: it refuses a
directory that is not a Git checkout at the pinned commit, and reads each file from that commit's
objects with Git's replacement objects disabled, never from a working tree. It trusts the checkout's
own Git metadata, including local configuration and any files it selects through `include.path`,
as well as the `git` executable and the process environment. Git receives no inherited `GIT_*`
variables and loads no system or global Git configuration, so an inherited `GIT_DIR` cannot select
another repository. The time zone and locale
tables come from the shared PHP fixtures, `timezones_locales.json` and the getter sweep, which
`scripts/kit parity sync` copies and CI checks against their owner's commit. The conformance tests
compare the digests of the embedded files with what PHP read.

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

## Limits, and what each one bounds

| Limit | Where it applies | What it does not bound |
| --- | --- | --- |
| 16 MiB of JSON text | One `attr.Parse`, `attr.ParseValue` or `attr.FromGo` call; a `json.RawMessage` or a `json.Number` nested in a Go value spends from the same budget, and `Country.UnmarshalJSON` refuses more before it reads a byte | The bytes of any other Go value, and the document `encoding/json` reads before it calls `UnmarshalJSON`: a limit on a request's size belongs where the request arrives |
| 64 levels | The nesting of JSON, and of Go values with their interfaces and pointers | Nothing else |
| 1,048,576 values | Created or reserved by one `Parse` or `FromGo` call; a slice's elements are reserved before the slice is copied, and the room left is measured before it is counted | A Go slice the caller built itself, before the call; and the size of a record built through many `With` calls, which grows by what one call accepts, each time |
| 512 bytes and 32 segments | The dotted path of `Where` and of `WherePath`, dots included: the bytes before `Where` splits the path, the segments after | The work a wildcard does, which is bounded by the record's size |
| 24 characters | The operator and the number an error message names | Nothing else |

A value that passes the limits still costs time in proportion to its size, up to one ordering of
its keys: an object keeps an index of its keys from 32 keys on, and so does every map the getters
build; `FromGo` orders a Go map's keys once, and `Translations()` its languages once. A getter walks
a dotted path a segment at a time and never splits it. `Where` reads its value as a number once,
each element of an array included, then compares every record of the long list with it. A
`json.Number` is read by JSON's grammar, where `strconv` also reads `NaN`, `Inf`, `+1` and `01`.
The constant is larger for some shapes: a document of 65,536 small numbers, 133 KB of JSON, takes
6.6 MB to decode. A query with multiple wildcards can still produce a large result, but it does not
build intermediate lists during traversal.

Each `With` copies the top-level record. Successive single-key additions take quadratic work as the
record grows. Use `New` to build the record with all its keys in one pass.

Malformed UTF-8 and an unpaired surrogate in a JSON string are accepted and replaced with U+FFFD,
as `encoding/json` does. They are neither an error nor a path into another file.

## Threats and controls

| Threat | Control | Evidence |
| --- | --- | --- |
| A large or deep value costs unbounded time or memory | the limits above | `TestParseLimitsAndErrors`, `TestFromGoHasOneBudget`, `TestErrorsClipLongValues`, `FuzzParse` |
| A record with very many keys costs time in proportion to the square of their number | `attr.Object` keeps an index from 32 keys on, and so do the maps `Languages`, `Currencies`, `NativeNames` and `Translations` build | `TestLargeObjectsStayQuick`: 65,536 keys in well under 2 s; `TestWideAttributesStayFast` |
| A `Where` path or value makes the package work once per record on the same text | 512 bytes and 32 segments, the bytes before the path is split, for `Where` and `WherePath` alike; the value is read once for all the records, each element of an array included | `TestAddPathBytes`, `TestWhereReadsJSONAsPHPDecodesIt`, `TestWhereReadsItsValueOnce`, `FuzzWhere`, `FuzzWherePath` |
| A code is used as a file path, as PHP's loader does | every code is looked up in a fixed table, and a file is named by the table's own spelling only: `Translations()` too, for a record the application built itself | `TestTraversalInputsAreNotFound`, `TestLookupIgnoresCase`, `FuzzLookup` |
| A caller changes the shared data for everyone | lists and maps returned by getters are copies; `With` returns a copy | `TestReturnedValuesAreCopies`, `TestWithCopies` |
| A data race under concurrent use | the caches are `sync.Once` and `atomic.Pointer`; the suite runs with `-race` | `TestConcurrentUse` |
| A panic on an input nobody wrote a test for | fuzz targets for every input above, with their seeds in the test files; `FuzzWhere` and `FuzzWherePath` also hold each result to the comparison, country by country; `FuzzNumber` holds `With`, `New` and `Where` to an oracle of JSON's number grammar written for the test; the two round-trip targets skip a value near the parser's limit, whose JSON can be a few bytes longer than its text | `FuzzParse`, `FuzzUnmarshalJSON`, `FuzzRecord`, `FuzzNumber`, `FuzzWhere`, `FuzzWherePath`, `FuzzLookup`, `FuzzRule` |
| A vulnerable dependency | the data packages import the standard library alone; `govulncheck` runs in CI | `deps_test.go`, `scripts/kit ci` |
| A supply-chain change to the data | the embedded files are generated from the pinned upstream commit, which the generator verifies in a Git checkout before it reads the commit's objects, replacement objects disabled, in an environment that names no other repository, and compared by SHA-256 | `internal/gen`'s `TestSourceReadsTheVerifiedObjects`, `TestSourceIgnoresTheGitEnvironment` and `TestVerifyUpstream`; `TestConformanceResources` and the assets' copies of it |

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

Run every fuzz target for a minute, run `scripts/kit ci`, run `GOARCH=386 go test` for the module's
own packages (`countryrule` cannot build there: the framework's `pagination` package has a constant
past a 32-bit `int`), and record the independent `review-port` audit and the independent security
review in the release pull request.
