# Validation

This page shows the `country` and `currency` validation rules of the `countryrule` package in a Laravel for Go form.

```go
import "github.com/bowerbird-si/laravel-go-countries/countryrule"
```

| Go | PHP | Passes |
| --- | --- | --- |
| `countryrule.Country()` | `'country'` | a two-letter country code in the data, in any case: `"NL"`, `"nl"`, `"Nl"` |
| `countryrule.Currency()` | `'currency'` | a three-letter currency code in the data, in any case: `"EUR"`, `"eur"` |

Any value that isn't a string fails, as PHP's `is_string` check does. A defined string type, such as
`type code string`, counts as a string.

## In a form

A rule is a value placed on a field with `rule.Field`. There is no service provider and nothing to
register.

```go
import (
	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/countryrule"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// order is a form that ships to a country and is paid in a currency.
type order struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

func (f *order) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, countryrule.Country()),
		rule.Field(&f.Currency, rule.Required, countryrule.Currency()),
	)
}

func checkout(r *web.Request) *web.Response {
	form, err := r.Validate[order]()
	if err != nil {
		return web.Fail(err)
	}
	country, _ := countries.Lookup(form.Country)
	return web.JSON(map[string]string{"country": country.Name(), "currency": form.Currency})
}
```

Register the handler with the application's other routes, for example `router.Post("/checkout", checkout)`
inside `laravel.Routes{API: …}`. A request with `{"country":"eg","currency":"EGP"}` answers
`{"country":"Egypt","currency":"EGP"}`. One with `{"country":"belgium","currency":"x"}` answers 422, and
the body's `errors` hold the rules' messages:

```json
{
  "errors": {
    "country": ["The country field must be a valid country code."],
    "currency": ["The currency field must be a valid currency code."]
  }
}
```

The package's tests run this route through a real application on every CI run.

## Required

Like every rule that is not a presence rule, `Country()` and `Currency()` skip a value that is missing,
`null` or blank. Add `rule.Required` when the field must be filled; without it, an empty country passes.
With it, a missing country fails with "The country field is required."

### What counts as blank

Laravel for Go treats every Unicode white space as blank. Laravel treats as blank exactly what `trim`
empties (a space, a tab, a newline, a carriage return, a NUL and a vertical tab), and it runs the rule
for a null. So an optional field passes here and fails in a PHP application when it holds `nil`, a
form feed or a space such as U+00A0 or U+3000, and fails here and passes in PHP when it holds a NUL.
With `rule.Required`, every one of these values fails the form in both. The rule itself answers as
PHP's rule does for each value.

## Messages

The default messages are the constants `countryrule.CountryMessage` and `countryrule.CurrencyMessage`.
PHP passes the translation keys `validation.invalid_country` and `validation.invalid_currency`, which it
ships no translation for. `Message` replaces the text, and the framework's placeholders such as
`:attribute` work in it:

```go
rule.Field(&f.Country, rule.Required, countryrule.Country().Message("Pick a country for :attribute."))
```

## Outside a request

`validation.Validate` checks a value without a request:

```go
type address struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

func (f *address) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, countryrule.Country()),
		rule.Field(&f.Currency, countryrule.Currency()),
	)
}

errs, err := validation.Validate(context.Background(), &address{Country: "nl", Currency: "euro"})
// errs.Messages("currency"): [The currency field must be a valid currency code.]
```

For a plain check in Go code, `countries.Valid(code)` is the country rule's test.

Next: [Time zones and locales](timezones-and-locales.md).
