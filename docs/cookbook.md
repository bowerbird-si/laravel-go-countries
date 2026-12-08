# Cookbook

Recipes for the jobs this package is imported for: a country selector, a checkout form, the flags of a region and time zones for a schedule. Each recipe's code is an `Example` function that CI runs.

## A country selector

**Goal.** A form needs every country in a list sorted by name, with the ISO alpha-2 code as each option's value. The short list is enough, and it is small.

**Setup.** The root package alone.

```go
options := slices.Clone(countries.Shortlist())
slices.SortFunc(options, func(a, b countries.Country) int { return strings.Compare(a.Name(), b.Name()) })
for _, c := range options[:3] {
	fmt.Println(c.Alpha2(), c.Name())
}
// Output:
// AF Afghanistan
// AL Albania
// DZ Algeria
```

The example prints the first three options; drop `[:3]` to walk all 250.

**How it works.** `Shortlist()` returns a fresh slice, so sorting it changes nothing that is shared. Each record holds the names, the codes, one calling code, one currency code and the emoji, which is all a selector needs. Take `All()` when the page shows more.

**Pitfalls.**

- `strings.Compare` orders by bytes, so a name that starts with a letter outside ASCII, such as Åland Islands, sorts after Zambia. Sort with a collator when the order must match what readers expect.
- Store the code, not the name.
- This is `Example_countrySelector` in `example_test.go`; CI runs it.

## A checkout form

**Goal.** Validate the country and the currency a customer picked, then store their codes as the data spells them.

**Setup.** The `countryrule` package and the framework's validation packages.

```go
type order struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

form := order{Country: "be", Currency: "eur"}
errs, err := validation.Validate(context.Background(), &form,
	rule.Field(&form.Country, rule.Required, countryrule.Country()),
	rule.Field(&form.Currency, rule.Required, countryrule.Currency()))
if err != nil {
	log.Fatal(err)
}
if len(errs) > 0 {
	fmt.Println(errs)
	return
}
country, _ := countries.Lookup(form.Country)
currency, _ := countries.LookupCurrency(form.Currency)
fmt.Println(len(errs), country.Alpha2(), currency.Code(), strings.EqualFold(form.Country, country.Alpha2()))
// Output:
// 0 BE EUR true
```

**How it works.** Both rules take a code in any case, so `be` and `eur` pass. `rule.Required` comes first: without it the rules skip a field that is missing, null or blank. A failed rule puts its message in `errs` and is no error, so the form shows `errs` to the customer and stops there. `Lookup` and `LookupCurrency` then give the records, whose `Alpha2()` and `Code()` are the uppercase spellings to store.

**Pitfalls.**

- A three-letter code fails the `country` rule, and so does `UK`, which is not an ISO code.
- The rules check that a code exists. They do not check that the application ships to that country.
- This is `Example_checkout` in `countryrule/example_test.go`; CI runs it. [Validation](validation.md) shows the same rules in a route.

## The flags of a region

**Goal.** Show a flag next to every member of the European Union.

**Setup.** The `flags` package next to the root package. It adds about 1.2 MB to the binary, so import it only in the program that shows flags.

```go
members, err := countries.Where("extra.eu_member", "==", true)
if err != nil {
	log.Fatal(err)
}
for _, c := range members[:2] {
	svg, _ := flags.SVG(c.Alpha2())
	fmt.Println(c.Name(), strings.HasPrefix(svg, "<svg"), len(svg))
}
// Output:
// Austria true 176
// Belgium true 204
```

**How it works.** `Where` runs over the long list and keeps its order, so the 27 members come out sorted by code, and dropping `[:2]` walks them all. `flags.SVG` takes the code in any case and returns the upstream's SVG document unchanged.

**Pitfalls.**

- The SVG is not sanitized. Serve it as `image/svg+xml` or show it in an `<img>` tag; see [Security](security.md).
- `extra.eu_member` is `true` for 27 countries, `false` for the United Kingdom and missing for the rest. For one country, `c.Extra().EUMember()` is `countries.True`, `countries.False` or `countries.Unknown`; its `True()` answers the same question as the query.
- This is `Example_euFlags` in `flags/example_test.go`, which CI runs.

## Time zones for a schedule

**Goal.** A scheduling form offers a country's time zones, and the application converts an instant into the one that was picked.

**Setup.** The root package. On a host without zoneinfo, add `import _ "time/tzdata"`.

```go
ch, _ := countries.Lookup("ch")
zones := ch.Timezones()
loc, err := time.LoadLocation(zones[0])
if err != nil {
	fmt.Println(err)
	return
}
noon := time.Date(2026, time.July, 1, 12, 0, 0, 0, time.UTC)
fmt.Println(noon.In(loc))
// Output:
// 2026-07-01 14:00:00 +0200 CEST
```

**How it works.** `Timezones()` returns the IANA names from a snapshot, the same on every server: one for Switzerland, `Europe/Zurich`. `time.LoadLocation` reads the rules from the host's zoneinfo, and `time/tzdata` links Go's copy into the binary.

**Pitfalls.**

- A name from the snapshot that the host's zoneinfo does not have gives an error. Handle it, as the example does.
- A country with several zones, such as the United States with 29, needs a choice, not the first one.
- This is `Example_timeZones` in `example_test.go`, which CI runs.

Next: [Migrating from PHP](migrating-from-php.md).
