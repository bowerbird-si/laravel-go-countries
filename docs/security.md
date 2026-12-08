# Security

What this package trusts, what it checks, and what the application has to do itself. The package holds data and decodes input an application may take from outside. It opens no network connection and reads no file at run time. Report a vulnerability the way [SECURITY.md](../SECURITY.md) says.

## Trust boundaries

| Input | Enters through | Who can influence it |
| --- | --- | --- |
| A code | `Lookup`, `Valid`, `LookupCurrency`, `flags.SVG`, `geojson.Lookup`, `divisions.Lookup`, `Set.Get`, and the lookups by language or currency code | Anyone who can send a string to the application |
| A path, an operator and a value | `Where`, `WherePath` | The application, and its users when it passes a request's JSON on as the value |
| A Go value | `New`, `With` | The application, often a decoded request |
| A JSON document | `json.Unmarshal` into a `Country` | A decoded request or a stored record |
| A field value | `countryrule.Country()`, `countryrule.Currency()` | Anyone who can submit the form |

The answers are computed from data embedded in the module or from the application's own values. Two answers are files passed through byte for byte: the SVG flag and the GeoJSON boundaries.

## Limits

| Input | Limit | Past it |
| --- | --- | --- |
| JSON text: a document for `json.Unmarshal` into a `Country`, the value of `Where`, or `json.RawMessage` or `json.Number` inside a Go value | 16 MiB in one call | `ErrInvalidValue` |
| Nesting, in JSON and in a Go value | 64 levels | `ErrInvalidValue` |
| A Go value for `New` or `With`, and any JSON document | 1,048,576 values created or reserved in one call, a slice's elements before it is copied | `ErrInvalidValue` |
| A `Where` path, dots included | 512 bytes, checked before the path is split, and 32 segments, counted after it | `ErrInvalidPath` |

The 16 MiB limit is the package's own parser's. `encoding/json` reads a whole document before it hands a `Country` to the package, so a limit on a request's size belongs where the request arrives. Malformed UTF-8 and unpaired surrogates in JSON strings are replaced with U+FFFD, as `encoding/json` does.

Building a record costs time in proportion to its size, up to one ordering of its keys: an object keeps an index of its keys from 32 on, `FromGo` orders a Go map's keys once, and `Translations()` orders the languages once. A document with tens of thousands of keys decodes in milliseconds; the constant is larger for some shapes, as 65,536 small numbers take 6.6 MB and 21 ms for 133 KB of JSON, and a query with three wildcards 1.2 MB and about 2 ms on the shipped data. A getter walks a dotted path a segment at a time and never splits it, and `Where` reads its value once for all the records it compares, each element of an array included. A `json.Number` follows JSON's grammar alone: `NaN`, `Inf`, `+1` and `01` are refused, where `strconv` reads them, and every record that is built marshals. The limits are for one call: a record built through many `With` calls grows by what one call accepts, each time. The limits, the index and those two reads have tests, and the fuzz targets below ran against them.

## What the package enforces

- A code is looked up in a table of the 250 codes, and a file is named by the table's own spelling only. The code is never used as a file path, where PHP's loader reads whichever file a path-like code names.
- Every list and map a getter returns is a copy, and `With` returns a copy of the country. A caller cannot change what another caller reads.
- The caches are safe for concurrent use, and the tests run with the race detector.
- The embedded files are generated from the pinned upstream commit's Git objects, read with Git's replacement objects disabled and with no variable of the environment that could name another repository, and a test compares each one's SHA-256 with what PHP read.

The fuzz targets are `FuzzParse` in `internal/attr` for the JSON decoder, and `FuzzUnmarshalJSON`, `FuzzRecord`, `FuzzNumber`, `FuzzWhere`, `FuzzWherePath`, `FuzzLookup` and `FuzzRule` in the packages that take the input. `FuzzWhere` and `FuzzWherePath` also hold every country `Where` returns to the comparison itself, and to the ones it leaves out, and `FuzzNumber` holds `With`, `New` and `Where` to an oracle of JSON's number grammar written for the test. Their seeds are in the test files, and five targets also have corpora committed under their package's `testdata/fuzz/`. The two round-trip targets skip a value near the parser's limit, whose JSON can be a few bytes longer than the text it came from. Run one for a minute with, for example:

```sh
go test -run '^$' -fuzz '^FuzzWhere$' -fuzztime 60s .
```

## What the application must still do

- **Authorization.** A valid country code says that the code exists, nothing about the user who sent it.
- **The SVG flag.** It is the upstream's file and is not sanitized. Serve it as `image/svg+xml` or show it in an `<img>` tag. Inline it into HTML only under a content security policy that allows what the file holds.
- **The GeoJSON.** It is passed through as the upstream ships it. Five countries' files, `bq`, `cw`, `ss`, `sx` and `xk`, have a feature without a geometry, which a parser that enforces RFC 7946 rejects.
- **A decoded record.** `json.Unmarshal` into a `Country` checks that the six mandatory attributes are present and not empty. It does not check that the record is one of the shipped countries. Use `Lookup` when it must be.
- **A required field.** The rules skip a value that is missing, null or blank. Add `rule.Required` when the field must be filled, also because the validator's blank set is wider than Laravel's; see [Validation](validation.md#what-counts-as-blank).
- **Paths and values from a request.** Build a `Where` path from a fixed set of segments. Pass a request's JSON on as the value only where the limits above are acceptable.
- **Time zones.** `Timezones()` names a snapshot; loading a name depends on the host's zoneinfo or on `time/tzdata`.

The design note for maintainers is [`design/threat-model.md`](../design/threat-model.md).
