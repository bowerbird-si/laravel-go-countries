# Time zones and locales

This page explains what `Timezones()` and `Locales()` return, where the lists come from, and how to load a time zone.

```go
us, _ := countries.Lookup("us")
zones := us.Timezones() // ["America/Adak", …, "Pacific/Honolulu"]
us.Locales()            // [… "en_US" …]

eg, _ := countries.Lookup("eg")
eg.Timezones() // ["Africa/Cairo"]
eg.Locales()   // ["ar_EG"]
```

## What the lists are

`Timezones()` returns the IANA time zone names of the country, as PHP's `getTimezones()` lists them with
`DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, $code)`. `Locales()` returns the ICU locales of
the country's region, as PHP's `getLocales()` lists them from `ResourceBundle::getLocales('')`, spelled as
ICU spells them (`"ar_EG"`, `"zh_Hant_TW"`).

PHP asks the server's tzdata and ICU, so the answer depends on the server. The port returns a snapshot
of the environment the conformance fixtures were generated in: tzdata 2026.5 and ICU 72.1, named at the top
of `zones_gen.go`. The lists are the same on every machine, and change only when the fixtures are
regenerated and a new release ships.

## Edge cases

- The code is matched exactly as the record spells it. The shipped data always uses upper case.
- A country without time zones or locales gives an empty slice. A record with the code `""` or `"0"`
  gives `nil`, as PHP returns `null` for both.
- Any other code with a byte length other than two gives an empty slice from `Timezones()`, where PHP throws a
  `ValueError`. A two-byte code that is no country gives an empty slice in both. This can only
  happen with a record built by `New` or changed by `With`.
- `Locales()` also answers for a UN M49 region code such as `"419"`, as ICU does.

## Load a time zone

The names are strings. Load one with the standard library when the application needs it:

```go
loc, err := time.LoadLocation(zones[0])
if err != nil {
	return err // the host has no zoneinfo for the name
}
now := time.Now().In(loc)
```

`time.LoadLocation` reads the host's zoneinfo. A host without it can link Go's copy into the binary with
`import _ "time/tzdata"`. A name from the snapshot that the host's zoneinfo doesn't have gives an error,
so handle it.

Next: [Cookbook](cookbook.md).
